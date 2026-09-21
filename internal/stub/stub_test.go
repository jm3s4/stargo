package stub_test

import (
	"fmt"
	"regexp"
	"testing"

	"go.starlark.net/starlark"

	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/stub"
)

// TestStub_Parity verifies that every Go builtin and constant in stdlib.All() has a corresponding declaration in stargo.pyi.
func TestStub_Parity(t *testing.T) {
	t.Parallel()

	pyi := string(stub.StargoPyi)
	if len(pyi) == 0 {
		t.Fatal("embedded stargo.pyi is empty")
	}

	modules := stdlib.All()

	for modName, dict := range modules {
		t.Run(modName, func(t *testing.T) {
			for symName, val := range dict {
				if hasAttrs, ok := val.(starlark.HasAttrs); ok {
					for _, attr := range hasAttrs.AttrNames() {
						attrVal, _ := hasAttrs.Attr(attr)
						switch attrVal.(type) {
						case *starlark.Builtin:
							re := regexp.MustCompile(fmt.Sprintf(`def\s+%s\s*\(`, regexp.QuoteMeta(attr)))
							if !re.MatchString(pyi) {
								t.Errorf("module %q struct %q missing method stub: def %s(...)", modName, symName, attr)
							}
						default:
							re := regexp.MustCompile(fmt.Sprintf(`\b%s\s*:`, regexp.QuoteMeta(attr)))
							if !re.MatchString(pyi) {
								t.Errorf("module %q struct %q missing field stub: %s:", modName, symName, attr)
							}
						}
					}
				} else if _, ok := val.(*starlark.Builtin); ok {
					re := regexp.MustCompile(fmt.Sprintf(`def\s+%s\s*\(`, regexp.QuoteMeta(symName)))
					if !re.MatchString(pyi) {
						t.Errorf("module %q missing function stub: def %s(...)", modName, symName)
					}
				}
			}
		})
	}
}
