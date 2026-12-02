package db

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/akita-protocol/go-utils/errors"
	"github.com/akita-protocol/go-utils/misc"
	"github.com/jmoiron/sqlx"
)

type BlockchainNetwork string

const (
	Bitcoin  BlockchainNetwork = "bitcoin"
	Ethereum BlockchainNetwork = "ethereum"
	Algorand BlockchainNetwork = "algorand"
	Solana   BlockchainNetwork = "solana"
)

type Collection struct {
	ID          string             `structs:"id,omitempty" db:"id" json:"id,omitempty"`
	NFDID       uint64             `structs:"nfd_id,omitempty" db:"nfd_id" json:"nfd_id,omitempty"`
	Name        string             `structs:"name,omitempty" db:"name" json:"name,omitempty"`
	Description *string            `structs:"description,omitempty" db:"description" json:"description,omitempty"`
	Banner      *uint64            `structs:"banner,omitempty" db:"banner" json:"banner,omitempty"`
	Avatar      *uint64            `structs:"avatar,omitempty" db:"avatar" json:"avatar,omitempty"`
	Network     *BlockchainNetwork `structs:"network,omitempty" db:"network" json:"network,omitempty"`
	Explicit    *bool              `structs:"explicit,omitempty" db:"explicit" json:"explicit,omitempty"`
	// UnrevealedImage is the ARC-53 collection's unrevealed_image: the image
	// every not-yet-revealed collectible shows (ipfs://<cid>).
	UnrevealedImage *string `structs:"unrevealed_image,omitempty" db:"unrevealed_image" json:"unrevealed_image,omitempty"`
}

func CollectionTableKeys() []string {
	return []string{"id", "nfd_id", "name", "description", "banner", "avatar", "network", "explicit", "unrevealed_image"}
}

func GetCollection[H Handle](h H, id string) (*Collection, error) {
	const op errors.Op = "GetCollection"
	query := fmt.Sprintf("select %s from %s.collections where id = ?", strings.Join(CollectionTableKeys(), ","), NFDDatabase())

	var c Collection
	err := h.Get(&c, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.E(pkg, op, errors.DatabaseResultNotFound, err, "Collection Not Found")
		}
		return nil, errors.E(pkg, op, err)
	}
	return &c, nil
}

func GetCollectionsByNFDID[H Handle](h H, nfdID uint64) (*[]Collection, error) {
	const op errors.Op = "GetCollectionsPaginated"
	query := fmt.Sprintf("select %s from %s.collections where nfd_id = ?", strings.Join(CollectionTableKeys(), ","), NFDDatabase())

	var collections []Collection
	err := h.Select(&collections, query, nfdID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.E(pkg, op, errors.DatabaseResultNotFound, err, "Collections Not Found")
		}
		return nil, errors.E(pkg, op, err)
	}

	return &collections, nil
}

func GetCollectionCreatorWallets[H Handle](h H, id string) (*[]NFDWallet, error) {
	const op errors.Op = "GetCollectionCreatorWallets"
	query := fmt.Sprintf("select %s from %s.nfd_wallet where id = (select nfd_id from %s.collections where id = ?) and verified = 1 order by deposit desc", strings.Join(NFDWalletTableKeys(), ","), NFDDatabase(), NFDDatabase())

	var wallets []NFDWallet
	err := h.Select(&wallets, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.E(pkg, op, errors.DatabaseResultNotFound, err, "Wallets Not Found")
		}
		return nil, errors.E(pkg, op, err)
	}

	return &wallets, nil
}

// GetCollectionByAssetID is a query that returns a collection by asset ID, this is used for reverse lookup when someone is viewing a specific asset
func GetCollectionByAssetID[H Handle](h H, assetID uint64, creator string, unitName string) (*Collection, error) {
	const op errors.Op = "GetCollectionByAssetID"
	query := fmt.Sprintf("select %s from %s.collections where nfd_id in(select id from %s.nfd_wallet where verified = 1 and address = ?) and ((exists(select id from %s.collection_prefix where %s.collections.id = id and left(?, char_length(prefix)) = prefix) and not exists(select id from %s.collection_excluded_asset where %s.collections.id = id and asa_id = ?)) or (exists(select id from %s.collection_asset where %s.collections.id = id and asa_id = ?)))", strings.Join(CollectionTableKeys(), ","), NFDDatabase(), NFDDatabase(), NFDDatabase(), NFDDatabase(), NFDDatabase(), NFDDatabase(), NFDDatabase(), NFDDatabase())
	var c Collection

	err := h.Get(&c, query, creator, unitName, assetID, assetID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.E(pkg, op, errors.DatabaseResultNotFound, err, "Collection Not Found")
		}
		return nil, errors.E(pkg, op, err)
	}

	return &c, nil
}

func GetCollectionsPaginated[H Handle](h H, start, limit uint64) (*[]Collection, error) {
	const op errors.Op = "GetCollectionsPaginated"
	query := fmt.Sprintf("select %s from %s.collections limit ?, ?", strings.Join(CollectionTableKeys(), ","), NFDDatabase())

	var collections []Collection
	err := h.Select(&collections, query, start, limit)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.E(pkg, op, errors.DatabaseResultNotFound, err, "Collections Not Found")
		}
		return nil, errors.E(pkg, op, err)
	}

	return &collections, nil
}

func DeleteCollectionsByNFDID[H Handle](h H, nfdID uint64) error {
	const op errors.Op = "DeleteCollectionsByNFDID"
	query := fmt.Sprintf("delete from %s.collections where nfd_id = ?", NFDDatabase())

	switch h := any(h).(type) {
	case *sqlx.Tx:
		stmt, err := h.Prepare(query)
		if err != nil {
			return errors.E(pkg, op, errors.Database, err, "Failed to Prepare Query")
		}

		_, err = stmt.Exec(nfdID)
		if err != nil {
			return errors.E(pkg, op, errors.Database, err, "Failed to Execute Query")
		}
	case *sqlx.DB:
		_, err := h.Exec(query, nfdID)
		if err != nil {
			return errors.E(pkg, op, errors.Database, err, "Failed to Execute Query")
		}
	}

	return nil
}

// DeleteCollectionNotIn deletes collections that are not included in a list for a given NFD
func DeleteCollectionNotIn[H Handle](h H, nfdID uint64, ids ...string) error {
	const op errors.Op = "DeleteCollectionNotIn"
	var err error
	data := append([]interface{}{nfdID}, misc.ToInterfaceSlice(ids)...)
	query := fmt.Sprintf("delete from %s.collections where nfd_id = ?", NFDDatabase())

	if len(ids) > 0 {
		qMarks := []rune(strings.Repeat("?, ", len(ids)))
		query += fmt.Sprintf(" and id not in (%s)", string(qMarks[0:len(qMarks)-2]))
	}

	switch h := any(h).(type) {
	case *sqlx.Tx:
		stmt, err := h.Prepare(query)
		if err != nil {
			return errors.E(pkg, op, errors.Database, err, "Failed to Prepare Query")
		}

		_, err = stmt.Exec(data...)
		if err != nil {
			return errors.E(pkg, op, errors.Database, err, "Failed to Execute Query")
		}
	case *sqlx.DB:
		_, err = h.Exec(query, data...)
		if err != nil {
			return errors.E(pkg, op, errors.Database, err, "Failed to Execute Query")
		}
	}

	return nil
}
