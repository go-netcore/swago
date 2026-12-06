package internal

import (
	"testing"

	"github.com/go-netcore/core"
)

func TestSwaggerUIOptionsNormalizesPrefixAndReturnsCopies(t *testing.T) {
	opts := core.New[*SwaggerUIOptions]()
	opts.RoutePreFix = "docs/"
	opts.SwaggerEndpoint("v1", "one")
	opts.SwaggerEndpoint("v1", "two")

	urls := opts.Urls()
	if len(urls) != 1 {
		t.Fatalf("duplicate version was not replaced: %v", urls)
	}
	if urls[0].Url != "/docs/v1/swagger.json" || urls[0].Name != "two" {
		t.Fatalf("unexpected descriptor: %+v", urls[0])
	}
	urls[0].Url = "mutated"
	if opts.Urls()[0].Url != "/docs/v1/swagger.json" {
		t.Fatal("Urls returned internal descriptors")
	}
}

func TestUrlDescriptorOrderingAndHashAreStable(t *testing.T) {
	left := &UrlDescriptor{Url: "/a", Name: "a", Version: "v1"}
	right := &UrlDescriptor{Url: "/b", Name: "b", Version: "v1"}
	if left.CompareTo(left) != 0 || left.CompareTo(right) >= 0 || right.CompareTo(left) <= 0 {
		t.Fatal("UrlDescriptor ordering is inconsistent")
	}
	if left.GetHashCode() != left.GetHashCode() || left.GetHashCode() == right.GetHashCode() {
		t.Fatal("UrlDescriptor hash is not stable and name-aware")
	}
}
