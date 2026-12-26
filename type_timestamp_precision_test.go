package carbon_test

import (
	"encoding/json"
	"testing"

	"github.com/dromara/carbon/v2"
)

type unsupportedPrecision int64

func (unsupportedPrecision) Precision() string { return "minute" }

func TestUnsupportedTimestampPrecision(t *testing.T) {
	original := carbon.CreateFromTimestamp(123, carbon.UTC)
	value := carbon.NewTimestampType[unsupportedPrecision](original)
	if data, err := json.Marshal(value); err == nil {
		t.Errorf("expected a precision error, got %s", data)
	}
	if err := json.Unmarshal([]byte("456"), value); err == nil {
		t.Error("expected a precision error when decoding")
	}
	if value.Carbon != original {
		t.Error("failed decode replaced the previous timestamp")
	}
}
