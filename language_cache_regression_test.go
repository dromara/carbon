package carbon

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetLocale_DoesNotCacheMissingLocales(t *testing.T) {
	count := func() (n int) {
		localeCache.Range(func(_, _ any) bool {
			n++
			return true
		})
		return n
	}

	before := count()
	for i := 0; i < 100; i++ {
		locale := fmt.Sprintf("missing-%d", i)
		assert.Error(t, NewLanguage().SetLocale(locale).Error)
		assert.Error(t, Parse("2020-08-05").SetLocale(locale).Error)
	}
	assert.Equal(t, before, count())

	assert.NoError(t, NewLanguage().SetLocale("en").Error)
	_, cached := localeCache.Load("lang/en.json")
	assert.True(t, cached)
}
