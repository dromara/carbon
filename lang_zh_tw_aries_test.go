package carbon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Taiwan calls Aries "牡羊座". "白羊座" is the name used in mainland China and
// stays in zh-CN.
func TestLanguage_TraditionalChinese_Aries(t *testing.T) {
	aries := Parse("2020-04-05", UTC)
	assert.Equal(t, "牡羊座", aries.Copy().SetLocale("zh-TW").Constellation())
	assert.Equal(t, "白羊座", aries.Copy().SetLocale("zh-CN").Constellation())

	// The neighbouring signs are unchanged.
	assert.Equal(t, "雙魚座", Parse("2020-03-20", UTC).SetLocale("zh-TW").Constellation())
	assert.Equal(t, "牡羊座", Parse("2020-03-21", UTC).SetLocale("zh-TW").Constellation())
	assert.Equal(t, "牡羊座", Parse("2020-04-19", UTC).SetLocale("zh-TW").Constellation())
	assert.Equal(t, "金牛座", Parse("2020-04-20", UTC).SetLocale("zh-TW").Constellation())
}
