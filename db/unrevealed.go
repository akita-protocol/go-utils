package db

import (
	"fmt"
	"strings"

	"github.com/akita-protocol/go-utils/errors"
)

// ImageCID returns the IPFS CID an image reference names, or "" when it names
// none. It accepts ipfs://<cid>, any https URL with /ipfs/<cid> or a
// <cid>.ipfs.<host> subdomain, and a bare CID. A path, query or fragment after
// the CID is dropped.
func ImageCID(ref string) string {
	ref = strings.TrimSpace(ref)
	switch {
	case ref == "":
		return ""
	case strings.HasPrefix(strings.ToLower(ref), "ipfs://"):
		ref = ref[len("ipfs://"):]
		ref = strings.TrimPrefix(ref, "ipfs/")
	case strings.Contains(ref, "/ipfs/"):
		ref = ref[strings.Index(ref, "/ipfs/")+len("/ipfs/"):]
	case strings.Contains(ref, ".ipfs."):
		host := ref[:strings.Index(ref, ".ipfs.")]
		if i := strings.LastIndex(host, "/"); i >= 0 {
			host = host[i+1:]
		}
		ref = host
	case strings.Contains(ref, "://"):
		return ""
	}

	if i := strings.IndexAny(ref, "/?#"); i >= 0 {
		ref = ref[:i]
	}
	if !isCID(ref) {
		return ""
	}
	return ref
}

// isCID is a shape check, not a decode: CIDv0 is 46 base58 characters starting
// with Qm, and CIDv1 here is base32 (b...) or base36 (k...), as gateways and
// ARC-19 resolvers write them.
func isCID(s string) bool {
	if len(s) < 46 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return strings.HasPrefix(s, "Qm") || s[0] == 'b' || s[0] == 'k'
}

// UnrevealedImageCID returns the CID of the collection's unrevealed image, or
// "" when it names none.
//
// ARC-19 collections are often minted with every reserve pointing at one
// placeholder metadata file and revealed one by one later. The ARC-53
// collection field unrevealed_image names that placeholder's image so clients
// can leave the unrevealed collectibles out of collection grids.
func (c *Collection) UnrevealedImageCID() string {
	if c == nil || c.UnrevealedImage == nil {
		return ""
	}
	return ImageCID(*c.UnrevealedImage)
}

// ClearCollectionUnrevealedImage sets a collection's unrevealed_image to NULL,
// which Update can't do because it leaves out nil fields.
func ClearCollectionUnrevealedImage[H Handle](h H, id string) error {
	const op errors.Op = "ClearCollectionUnrevealedImage"
	query := fmt.Sprintf("update %s.collections set unrevealed_image = null where id = ?", NFDDatabase())
	if _, err := h.Exec(query, id); err != nil {
		return errors.E(pkg, op, err)
	}
	return nil
}

// escapeLike makes s match itself literally in a LIKE pattern, with MySQL's
// default backslash escape.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// hiddenImagesClause leaves out assets whose image_url contains any of the
// given references (a CID or a full image URL). Assets without an image_url
// stay, so an asset whose metadata has not resolved yet is never hidden.
func hiddenImagesClause(hidden []string) (string, []interface{}) {
	clause := ""
	args := []interface{}{}
	for _, ref := range hidden {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}
		clause += " and (image_url is null or image_url not like ?)"
		args = append(args, "%"+escapeLike(ref)+"%")
	}
	return clause, args
}
