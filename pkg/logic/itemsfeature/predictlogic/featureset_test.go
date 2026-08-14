package predictlogic

import (
	_ "embed"
	"encoding/json"
	"testing"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	gogoproto "github.com/gogo/protobuf/proto"
	"github.com/golang/protobuf/proto" //nolint:staticcheck // Just for benchmark.
	"github.com/stretchr/testify/assert"
)

//go:embed feature-set-test-data.json
var featureSetBytes []byte

var featureSet *feature.FeatureSet

func init() {
	featureSet = &feature.FeatureSet{}
	if err := json.Unmarshal(featureSetBytes, &featureSet); err != nil {
		panic(err)
	}
}

func BenchmarkGogoProtoClone(b *testing.B) {
	for i := 0; i < b.N; i++ {
		message := gogoproto.Clone(featureSet)
		_, ok := message.(*feature.FeatureSet)
		if !ok {
			b.Fatalf("proto.Clone failed")
		}
	}
}

func BenchmarkProtoClone(b *testing.B) {
	for i := 0; i < b.N; i++ {
		message := proto.Clone(featureSet)
		_, ok := message.(*feature.FeatureSet)
		if !ok {
			b.Fatalf("proto.Clone failed")
		}
	}
}

func TestClone(t *testing.T) {
	assert.Equal(t, proto.Clone(featureSet), gogoproto.Clone(featureSet))
}

func BenchmarkProtoMarshal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := proto.Marshal(featureSet)
		if err != nil {
			b.Fatalf("proto.Marshal failed")
		}
	}
}

func BenchmarkGogoProtoMarshal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := gogoproto.Marshal(featureSet)
		if err != nil {
			b.Fatalf("proto.Marshal failed")
		}
	}
}
