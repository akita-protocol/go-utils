package db

import (
	"strings"
)

// UnrevealedImageExtraKey is the ARC-53 collection extras key that names the
// image every not-yet-revealed collectible in the collection shows, as an IPFS
// URL (ipfs://<cid>), a gateway URL (https://host/ipfs/<cid>) or a bare CID.
//
// ARC-19 collections are often minted with every reserve pointing at one
// placeholder metadata file and revealed one by one later. Naming that
// placeholder's image lets clients leave the unrevealed collectibles out of
// collection grids.
const UnrevealedImageExtraKey = "unrevealed_image"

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

// UnrevealedImageCID returns the CID of a collection's unrevealed image, read
// from its extras, or "" when the collection names none.
func UnrevealedImageCID(extras []CollectionExtras) string {
	for _, extra := range extras {
		if strings.EqualFold(strings.TrimSpace(extra.Key), UnrevealedImageExtraKey) {
			return ImageCID(extra.Value)
		}
	}
	return ""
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
