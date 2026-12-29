package runtimecfg

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sarchlab/zeonica/cgra"
	"github.com/sarchlab/zeonica/config"
)

const linkOverridesSpec = `
cgra_defaults:
  rows: 1
  columns: 4
link_overrides:
  - src_cgra_x: 0
    src_cgra_y: 0
    dst_cgra_x: 0
    dst_cgra_y: 0
    src_tile_x: 0
    src_tile_y: 0
    dst_tile_x: 2
    dst_tile_y: 0
    latency: 2
    bandwidth: 32
  - src_tile_x: 3
    src_tile_y: 0
    dst_tile_x: 1
    dst_tile_y: 0
    existence: false
`

func TestLoadRuntimeResolvesLinkOverrides(t *testing.T) {
	specPath := filepath.Join(t.TempDir(), "arch_spec.yaml")
	if err := os.WriteFile(specPath, []byte(linkOverridesSpec), 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	rt, err := LoadRuntime(specPath, "link-overrides")
	if err != nil {
		t.Fatalf("LoadRuntime returned error: %v", err)
	}

	want := []config.LinkOverride{
		{SrcX: 0, SrcY: 0, DstX: 2, DstY: 0, Existence: true},
		{SrcX: 3, SrcY: 0, DstX: 1, DstY: 0, Existence: false},
	}
	if !reflect.DeepEqual(rt.Config.LinkOverrides, want) {
		t.Fatalf("unexpected link overrides: %+v", rt.Config.LinkOverrides)
	}

	side, found := cgra.LookupSkipLinkSide("X-2Y0")
	if !found {
		t.Fatal("skip link side X-2Y0 was not registered by BuildRuntime")
	}
	_ = rt.Device.GetTile(2, 0).GetPort(side)
}

func TestResolveInvalidLinkOverrides(t *testing.T) {
	cases := map[string]struct {
		entry LinkOverrideEntry
		want  string
	}{
		"missing field": {
			entry: LinkOverrideEntry{SrcTileX: intPtr(0), SrcTileY: intPtr(0), DstTileX: intPtr(2)},
			want:  "dst_tile_y is required",
		},
		"outside grid": {
			entry: LinkOverrideEntry{SrcTileX: intPtr(0), SrcTileY: intPtr(0), DstTileX: intPtr(4), DstTileY: intPtr(0)},
			want:  "outside the 4x1 grid",
		},
		"self link": {
			entry: LinkOverrideEntry{SrcTileX: intPtr(1), SrcTileY: intPtr(0), DstTileX: intPtr(1), DstTileY: intPtr(0)},
			want:  "connects a tile to itself",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			spec := ArchSpec{
				CGRADefaults:  CGRADefaults{Rows: 1, Columns: 4},
				LinkOverrides: []LinkOverrideEntry{tc.entry},
			}
			_, err := Resolve(spec, "link-overrides-invalid")
			if err == nil {
				t.Fatal("expected invalid link override error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
