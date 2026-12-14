package snapshot

import (
	"io"
	"testing"

	bksnapshot "github.com/moby/buildkit/snapshot"
	"github.com/moby/moby/v2/daemon/internal/layer"
	"github.com/opencontainers/go-digest"
	"gotest.tools/v3/assert"
)

type testLayer struct{ id string }

func (*testLayer) TarStream() (io.ReadCloser, error)                  { return nil, nil }
func (*testLayer) TarStreamFrom(layer.ChainID) (io.ReadCloser, error) { return nil, nil }
func (*testLayer) ChainID() layer.ChainID                             { return "test" }
func (*testLayer) DiffID() layer.DiffID                               { return "test" }
func (*testLayer) Parent() layer.Layer                                { return nil }
func (*testLayer) Size() int64                                        { return 0 }
func (*testLayer) DiffSize() int64                                    { return 0 }
func (*testLayer) Metadata() (map[string]string, error)               { return nil, nil }

func TestChainID(t *testing.T) {
	chainID := digest.FromString("layer")
	s := &snapshotter{}

	for _, key := range []string{
		chainID.String(),
		bksnapshot.LayerSnapshotID(chainID),
	} {
		got, ok := s.chainID(key)
		assert.Assert(t, ok)
		assert.Equal(t, got, chainID)
	}

	for _, key := range []string{
		"not-a-snapshot",
		"buildkit-layer-snapshot-v1-sha256-invalid",
		"buildkit-layer-snapshot-v2-sha256-" + chainID.Encoded(),
	} {
		_, ok := s.chainID(key)
		assert.Assert(t, !ok)
	}
}

func TestLayerParentSnapshotID(t *testing.T) {
	chainID := digest.FromString("parent")
	assert.Equal(t, layerParentSnapshotID("sha256:"+digest.FromString("child").Encoded(), chainID), chainID.String())
	assert.Equal(t, layerParentSnapshotID(bksnapshot.LayerSnapshotID(digest.FromString("child")), chainID), bksnapshot.LayerSnapshotID(chainID))
}

func TestRemoveRefsRemovesAllAliases(t *testing.T) {
	l := &testLayer{id: "layer"}
	other := &testLayer{id: "other"}
	s := &snapshotter{refs: map[string]layer.Layer{
		"primary": l,
		"alias":   l,
		"other":   other,
	}}

	s.removeRefs(l)
	assert.Equal(t, len(s.refs), 1)
	assert.Equal(t, s.refs["other"], other)
}
