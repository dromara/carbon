package julian

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// A modified Julian day gets a sixth digit on 2132-08-31. Those values were
// rejected, so a date from then on could not be read back from its own MJD.
func TestNewJulian_SixDigitMJD(t *testing.T) {
	t.Run("six digits", func(t *testing.T) {
		assert.Equal(t, 2500000.5, NewJulian(100000).JD())
		assert.Equal(t, 100000.0, NewJulian(100000).MJD())
		assert.Equal(t, "2132-09-01 00:00:00 +0000 UTC", NewJulian(100000).ToGregorian().String())
		assert.Equal(t, "2200-01-01 12:00:00 +0000 UTC", NewJulian(124593.5).ToGregorian().String())
	})

	t.Run("round trip", func(t *testing.T) {
		for _, want := range []time.Time{
			time.Date(2132, 8, 30, 0, 0, 0, 0, time.UTC),
			time.Date(2132, 8, 31, 0, 0, 0, 0, time.UTC),
			time.Date(2132, 9, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2200, 1, 1, 6, 0, 0, 0, time.UTC),
			time.Date(3000, 12, 31, 18, 0, 0, 0, time.UTC),
		} {
			mjd := FromStdTime(want).MJD()
			assert.Equal(t, want.String(), NewJulian(mjd).ToGregorian().String(), "MJD %v", mjd)
		}
	})

	t.Run("seven digits stay a julian day", func(t *testing.T) {
		assert.Equal(t, 2500000.0, NewJulian(2500000).JD())
		assert.Equal(t, 99999.5, NewJulian(2500000).MJD())
	})
}
