package db

import (
	"reflect"
	"testing"
)

const placeholderCID = "bafybeibobao2emims3pzwjvi6vysazm7ujhjjiebsv2nzhy62wqf6qa7xm"

func TestImageCID(t *testing.T) {
	cases := map[string]string{
		"":                                    "",
		placeholderCID:                        placeholderCID,
		"  " + placeholderCID + " ":           placeholderCID,
		"ipfs://" + placeholderCID:            placeholderCID,
		"ipfs://ipfs/" + placeholderCID:       placeholderCID,
		"ipfs://" + placeholderCID + "/1.png": placeholderCID,
		"https://ipfs.akita.community/ipfs/" + placeholderCID:         placeholderCID,
		"https://ipfsgw.nf.domains/ipfs/" + placeholderCID + "?w=200": placeholderCID,
		"https://" + placeholderCID + ".ipfs.dweb.link/":              placeholderCID,
		"QmYwAPJzv5CZsnA625s3Xf2nemtYgPpHdWEz79ojWnPbdG":              "QmYwAPJzv5CZsnA625s3Xf2nemtYgPpHdWEz79ojWnPbdG",
		"https://example.com/image.png":                               "",
		"not a cid":                                                   "",
		"ipfs://short":                                                "",
	}
	for in, want := range cases {
		if got := ImageCID(in); got != want {
			t.Errorf("ImageCID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUnrevealedImageCID(t *testing.T) {
	extras := []CollectionExtras{
		{Key: "website", Value: "https://akita.community"},
		{Key: "Unrevealed_Image", Value: "ipfs://" + placeholderCID},
	}
	if got := UnrevealedImageCID(extras); got != placeholderCID {
		t.Fatalf("UnrevealedImageCID = %q, want %q", got, placeholderCID)
	}
	if got := UnrevealedImageCID(nil); got != "" {
		t.Fatalf("UnrevealedImageCID(nil) = %q, want empty", got)
	}
	if got := UnrevealedImageCID([]CollectionExtras{{Key: "unrevealed_image", Value: "https://example.com/x.png"}}); got != "" {
		t.Fatalf("a non-IPFS value names no CID, got %q", got)
	}
}

func TestHiddenImagesClause(t *testing.T) {
	clause, args := hiddenImagesClause([]string{"", placeholderCID, "https://cdn/x_1%.png"})
	wantClause := " and (image_url is null or image_url not like ?) and (image_url is null or image_url not like ?)"
	if clause != wantClause {
		t.Fatalf("clause = %q", clause)
	}
	wantArgs := []interface{}{"%" + placeholderCID + "%", `%https://cdn/x\_1\%.png%`}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %#v", args)
	}
	if clause, args := hiddenImagesClause(nil); clause != "" || len(args) != 0 {
		t.Fatalf("no hidden images must add nothing, got %q %v", clause, args)
	}
}
