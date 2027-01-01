package carbon

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"unicode"

	"github.com/stretchr/testify/suite"
)

type LanguageSuite struct {
	suite.Suite
}

func TestLanguageSuite(t *testing.T) {
	suite.Run(t, new(LanguageSuite))
}

func (s *LanguageSuite) TestLanguage_Copy() {
	s.Run("copy nil language", func() {
		var oldLang *Language
		newCarbon := oldLang.Copy()

		s.Nil(oldLang)
		s.Nil(newCarbon)
	})

	s.Run("copy nil resources", func() {
		oldLang := NewLanguage()
		oldLang.resources = nil
		newCarbon := oldLang.Copy()
		s.Nil(oldLang.resources)
		s.Nil(newCarbon.resources)
	})

	s.Run("copy dir", func() {
		oldLang := NewLanguage()
		oldLang.dir = "lang"
		newCarbon := oldLang.Copy()
		s.Equal(oldLang.dir, newCarbon.dir)
	})

	s.Run("copy locale", func() {
		oldLang := NewLanguage()
		oldLang.locale = "en"
		newCarbon := oldLang.Copy()
		s.Equal(oldLang.locale, newCarbon.locale)
	})

	s.Run("copy shared resources", func() {
		oldLang := NewLanguage()
		oldLang.SetLocale("en")
		newLang := oldLang.Copy()

		s.True(newLang.shared)
		s.Equal(oldLang.resources, newLang.resources)

		newLang.SetResources(map[string]string{
			"months": "Ⅰ|Ⅱ|Ⅲ|Ⅳ|Ⅴ|Ⅵ|Ⅶ|Ⅷ|Ⅸ|Ⅹ|Ⅺ|Ⅻ",
		})
		s.False(newLang.shared)
		s.NotEqual(oldLang.resources, newLang.resources)
	})

	s.Run("copy resources", func() {
		oldLang := NewLanguage()
		oldLang.SetLocale("en").SetResources(map[string]string{
			"months":       "Ⅰ月|Ⅱ月|Ⅲ月|Ⅳ月|Ⅴ月|Ⅵ月|Ⅶ月|Ⅷ月|Ⅸ月|Ⅹ月|Ⅺ月|Ⅻ月",
			"short_months": "Ⅰ|Ⅱ|Ⅲ|Ⅳ|Ⅴ|Ⅵ|Ⅶ|Ⅷ|Ⅸ|Ⅹ|Ⅺ|Ⅻ",
		})
		newCarbon := oldLang.Copy()
		s.Equal(oldLang.resources, newCarbon.resources)
	})
}

func (s *LanguageSuite) TestLanguage_SetLocale() {
	s.Run("nil language", func() {
		var lang *Language
		lang.SetLocale("en")
		s.Empty(Parse("2020-08-05 13:14:15").SetLanguage(lang).ToMonthString())
	})

	s.Run("error locale", func() {
		lang := NewLanguage()
		lang.SetLocale("xxx")
		s.Error(lang.Error)
		s.Empty(Parse("2020-08-05 13:14:15").SetLanguage(lang).ToMonthString())
	})

	s.Run("empty locale", func() {
		lang := NewLanguage()
		lang.SetLocale("")
		s.Error(lang.Error)
		s.Empty(Parse("2020-08-05 13:14:15").SetLanguage(lang).ToMonthString())
	})

	s.Run("valid carbon", func() {
		lang := NewLanguage()

		lang.SetLocale("en")
		s.Nil(lang.Error)
		s.Equal("Leo", Parse("2020-08-05").SetLanguage(lang).Constellation())
		s.Equal("Summer", Parse("2020-08-05").SetLanguage(lang).Season())
		s.Equal("4 years before", Parse("2020-08-05").SetLanguage(lang).DiffForHumans(Parse("2024-08-05")))
		s.Equal("August", Parse("2020-08-05").SetLanguage(lang).ToMonthString())
		s.Equal("Aug", Parse("2020-08-05").SetLanguage(lang).ToShortMonthString())
		s.Equal("Wednesday", Parse("2020-08-05").SetLanguage(lang).ToWeekString())
		s.Equal("Wed", Parse("2020-08-05").SetLanguage(lang).ToShortWeekString())

		lang.SetLocale("zh-CN")
		s.Nil(lang.Error)
		s.Equal("狮子座", Parse("2020-08-05").SetLanguage(lang).Constellation())
		s.Equal("夏季", Parse("2020-08-05").SetLanguage(lang).Season())
		s.Equal("4 年前", Parse("2020-08-05").SetLanguage(lang).DiffForHumans(Parse("2024-08-05")))
		s.Equal("八月", Parse("2020-08-05").SetLanguage(lang).ToMonthString())
		s.Equal("8月", Parse("2020-08-05").SetLanguage(lang).ToShortMonthString())
		s.Equal("星期三", Parse("2020-08-05").SetLanguage(lang).ToWeekString())
		s.Equal("周三", Parse("2020-08-05").SetLanguage(lang).ToShortWeekString())
	})

	s.Run("error language", func() {
		lang := NewLanguage()
		lang.Error = fmt.Errorf("test error")
		lang.SetLocale("en")
		s.Error(lang.Error)
	})

	s.Run("early return - same locale with resources", func() {
		lang := NewLanguage()
		lang.SetLocale("en")
		s.Nil(lang.Error)

		// 再次设置相同语言，应该触发早期返回
		lang.SetLocale("en")
		s.Nil(lang.Error)
		s.Equal("en", lang.locale)
		s.NotNil(lang.resources)
		s.True(len(lang.resources) > 0)
	})

	s.Run("early return - same locale but no resources", func() {
		lang := NewLanguage()
		lang.locale = "en"
		lang.resources = nil

		// 设置相同语言但resources为nil，不应该触发早期返回
		lang.SetLocale("en")
		s.Nil(lang.Error)
		s.NotNil(lang.resources)
		s.True(len(lang.resources) > 0)
	})

	s.Run("early return - same locale but empty resources", func() {
		lang := NewLanguage()
		lang.locale = "en"
		lang.resources = make(map[string]string)

		// 设置相同语言但resources为空，不应该触发早期返回
		lang.SetLocale("en")
		s.Nil(lang.Error)
		s.NotNil(lang.resources)
		s.True(len(lang.resources) > 0)
	})
}

func (s *LanguageSuite) TestLanguage_SetResources() {
	s.Run("nil language", func() {
		var lang *Language
		lang.SetResources(map[string]string{
			"months":       "Ⅰ月|Ⅱ月|Ⅲ月|Ⅳ月|Ⅴ月|Ⅵ月|Ⅶ月|Ⅷ月|Ⅸ月|Ⅹ月|Ⅺ月|Ⅻ月",
			"short_months": "Ⅰ|Ⅱ|Ⅲ|Ⅳ|Ⅴ|Ⅵ|Ⅶ|Ⅷ|Ⅸ|Ⅹ|Ⅺ|Ⅻ",
		})
		s.Empty(Parse("2020-08-05 13:14:15").SetLanguage(lang).ToMonthString())
	})

	s.Run("nil resources", func() {
		lang := NewLanguage()
		lang.SetResources(nil)
		s.Error(lang.Error)
		s.Empty(Parse("2020-08-05 13:14:15").SetLanguage(lang).ToMonthString())
	})

	s.Run("empty resources", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{})
		s.Error(lang.Error)
		s.Empty(Parse("2020-08-05 13:14:15").SetLanguage(lang).ToMonthString())
	})

	s.Run("set some resources", func() {
		lang := NewLanguage()
		lang.SetLocale("en").SetResources(map[string]string{
			"months":       "Ⅰ月|Ⅱ月|Ⅲ月|Ⅳ月|Ⅴ月|Ⅵ月|Ⅶ月|Ⅷ月|Ⅸ月|Ⅹ月|Ⅺ月|Ⅻ月",
			"short_months": "Ⅰ|Ⅱ|Ⅲ|Ⅳ|Ⅴ|Ⅵ|Ⅶ|Ⅷ|Ⅸ|Ⅹ|Ⅺ|Ⅻ",
		})
		s.Nil(lang.Error)

		s.Equal("Leo", Parse("2020-08-05").SetLanguage(lang).Constellation())
		s.Equal("Summer", Parse("2020-08-05").SetLanguage(lang).Season())
		s.Equal("4 years before", Parse("2020-08-05").SetLanguage(lang).DiffForHumans(Parse("2024-08-05")))
		s.Equal("Ⅷ月", Parse("2020-08-05").SetLanguage(lang).ToMonthString())
		s.Equal("Ⅷ", Parse("2020-08-05").SetLanguage(lang).ToShortMonthString())
		s.Equal("Wednesday", Parse("2020-08-05").SetLanguage(lang).ToWeekString())
		s.Equal("Wed", Parse("2020-08-05").SetLanguage(lang).ToShortWeekString())
	})

	// https://github.com/dromara/carbon/issues/349
	s.Run("issue349", func() {
		lang1 := NewLanguage().SetLocale("en")
		lang1.SetResources(map[string]string{
			"months": "Ⅰ月|Ⅱ月|Ⅲ月|Ⅳ月|Ⅴ月|Ⅵ月|Ⅶ月|Ⅷ月|Ⅸ月|Ⅹ月|Ⅺ月|Ⅻ月",
		})
		s.Equal("Ⅷ月", Parse("2020-08-05").SetLanguage(lang1).ToMonthString())

		// the cached resources must stay untouched for every other instance
		lang2 := NewLanguage().SetLocale("en")
		s.Equal("August", Parse("2020-08-05").SetLanguage(lang2).ToMonthString())
	})

	s.Run("set all resources", func() {
		resources := map[string]string{
			"constellations": "Aries|Taurus|Gemini|Cancer|Leo|Virgo|Libra|Scorpio|Sagittarius|Capricorn|Aquarius|Pisces",
			"seasons":        "spring|summer|autumn|winter",
			"months":         "January|February|March|April|May|June|July|August|September|October|November|December",
			"short_months":   "Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec",
			"weeks":          "Sunday|Monday|Tuesday|Wednesday|Thursday|Friday|Saturday",
			"short_weeks":    "Sun|Mon|Tue|Wed|Thu|Fri|Sat",
			"year":           "1 yr|%d yrs",
			"month":          "1 mo|%d mos",
			"week":           "%dw",
			"day":            "%dd",
			"hour":           "%dh",
			"minute":         "%dm",
			"second":         "%ds",
			"now":            "just now",
			"ago":            "%s ago",
			"from_now":       "in %s",
			"before":         "%s before",
			"after":          "%s after",
		}

		lang := NewLanguage()
		lang.SetResources(resources)
		s.Nil(lang.Error)

		s.Equal("Leo", Parse("2020-08-05").SetLanguage(lang).Constellation())
		s.Equal("summer", Parse("2020-08-05").SetLanguage(lang).Season())
		s.Equal("4 yrs before", Parse("2020-08-05").SetLanguage(lang).DiffForHumans(Parse("2024-08-05")))
		s.Equal("August", Parse("2020-08-05").SetLanguage(lang).ToMonthString())
		s.Equal("Aug", Parse("2020-08-05").SetLanguage(lang).ToShortMonthString())
		s.Equal("Wednesday", Parse("2020-08-05").SetLanguage(lang).ToWeekString())
		s.Equal("Wed", Parse("2020-08-05").SetLanguage(lang).ToShortWeekString())
	})

	s.Run("error language", func() {
		lang := NewLanguage()
		lang.Error = fmt.Errorf("test error")
		lang.SetResources(map[string]string{"month": "1 month"})
		s.Error(lang.Error)
	})
}

func (s *LanguageSuite) TestLanguage_translate() {
	s.Run("nil language", func() {
		var lang *Language
		s.Empty(lang.translate("month", 1))
	})

	s.Run("nil resources", func() {
		lang := NewLanguage()
		lang.resources = nil
		s.Empty(lang.translate("month", 1))
	})

	s.Run("empty resources", func() {
		lang := NewLanguage()
		lang.resources = make(map[string]string)
		// Empty resources will trigger SetLocale(DefaultLocale) and retry
		result := lang.translate("month", 1)
		s.NotEmpty(result) // Should get default locale result
	})

	s.Run("unit not exists", func() {
		lang := NewLanguage()
		lang.SetLocale("en")
		s.Empty(lang.translate("nonexistent", 1))
	})

	s.Run("single slice item", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month",
		})
		s.Equal("1 month", lang.translate("month", 1))
		s.Equal("1 month", lang.translate("month", 5)) // Single slice always returns the same
	})

	s.Run("single slice item with placeholder", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "%d months",
		})
		s.Equal("1 months", lang.translate("month", 1))
		s.Equal("5 months", lang.translate("month", 5))
	})

	s.Run("multiple slice items - normal case", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month|%d months",
		})
		s.Equal("1 month", lang.translate("month", 1))
		s.Equal("5 months", lang.translate("month", 5))
	})

	s.Run("multiple slice items - index out of range", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month|%d months",
		})
		// getAbsValue(10) = 10, len(slice) = 2, so use slice[len(slice)-1]
		s.Equal("10 months", lang.translate("month", 10))
	})

	// the counts and forms follow the CLDR "ar" plural rules: one, two, few (3-10 mod 100),
	// many (11-99 mod 100) and other
	s.Run("arabic plural forms", func() {
		ar := NewLanguage().SetLocale("ar")
		s.Equal("1 سنة", ar.translate("year", 1))
		s.Equal("2 سنتين", ar.translate("year", 2))
		s.Equal("3 سنوات", ar.translate("year", 3))
		s.Equal("10 سنوات", ar.translate("year", 10))
		s.Equal("11 سنة", ar.translate("year", 11))
		s.Equal("99 سنة", ar.translate("year", 99))
		s.Equal("100 سنة", ar.translate("year", 100))
		s.Equal("103 سنوات", ar.translate("year", 103))
		s.Equal("111 سنة", ar.translate("year", 111))
		s.Equal("2 شهرين", ar.translate("month", 2))
		s.Equal("5 أشهر", ar.translate("month", 5))
		s.Equal("11 شهرًا", ar.translate("month", 11))
		s.Equal("100 شهر", ar.translate("month", 100))
		s.Equal("2 يومين", ar.translate("day", 2))
		s.Equal("12 يومًا", ar.translate("day", 12))
		s.Equal("-11 شهرًا", ar.translate("month", -11))
	})

	s.Run("romanian plural forms", func() {
		ro := NewLanguage().SetLocale("ro")
		s.Equal("1 zi", ro.translate("day", 1))
		s.Equal("2 zile", ro.translate("day", 2))
		s.Equal("19 zile", ro.translate("day", 19))
		s.Equal("20 de zile", ro.translate("day", 20))
		s.Equal("21 de zile", ro.translate("day", 21))
		s.Equal("99 de luni", ro.translate("month", 99))
		s.Equal("100 de luni", ro.translate("month", 100))
		s.Equal("101 luni", ro.translate("month", 101))
		s.Equal("119 săptămîni", ro.translate("week", 119))
		s.Equal("120 de săptămîni", ro.translate("week", 120))
		s.Equal("-20 de ani", ro.translate("year", -20))

		// two custom forms keep working
		ro.SetResources(map[string]string{"day": "1 z|%d z"})
		s.Equal("5 z", ro.translate("day", 5))
		s.Equal("25 z", ro.translate("day", 25))
	})

	s.Run("slavic plural forms", func() {
		uk := NewLanguage().SetLocale("uk")
		s.Equal("день", uk.translate("day", 1))
		s.Equal("2 дні", uk.translate("day", 2))
		s.Equal("5 днів", uk.translate("day", 5))
		s.Equal("11 днів", uk.translate("day", 11))
		s.Equal("21 день", uk.translate("day", 21))
		s.Equal("22 дні", uk.translate("day", 22))
		s.Equal("101 день", uk.translate("day", 101))
		s.Equal("112 днів", uk.translate("day", 112))
		s.Equal("-21 день", uk.translate("day", -21))

		ru := NewLanguage().SetLocale("ru")
		s.Equal("21 день", ru.translate("day", 21))
		s.Equal("22 дня", ru.translate("day", 22))
		s.Equal("12 дней", ru.translate("day", 12))
		s.Equal("101 день", ru.translate("day", 101))
		s.Equal("104 дня", ru.translate("day", 104))

		pl := NewLanguage().SetLocale("pl")
		s.Equal("1 dzień", pl.translate("day", 1))
		s.Equal("21 dni", pl.translate("day", 21))
		s.Equal("22 lata", pl.translate("year", 22))
		s.Equal("21 lat", pl.translate("year", 21))
		s.Equal("112 lat", pl.translate("year", 112))
		s.Equal("102 lata", pl.translate("year", 102))
	})

	s.Run("negative value without placeholder", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month|months",
		})
		// getAbsValue(-5) = 5, slice[5-1] = slice[4] doesn't exist, use slice[len(slice)-1]
		s.Equal("months", lang.translate("month", -5))
	})

	s.Run("negative value with placeholder", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month|%d months",
		})
		s.Equal("-5 months", lang.translate("month", -5))
	})

	s.Run("large positive value", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month|%d months",
		})
		s.Equal("1000 months", lang.translate("month", 1000))
	})

	s.Run("large negative value", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month|%d months",
		})
		s.Equal("-1000 months", lang.translate("month", -1000))
	})

	s.Run("negative value in range without placeholder", func() {
		lang := NewLanguage()
		lang.SetResources(map[string]string{
			"month": "1 month|months|many months",
		})
		s.Equal("-months", lang.translate("month", -2))
	})

	s.Run("test nil check after SetLocale with error", func() {
		// Create a lang with error state that prevents SetLocale from loading
		lang := NewLanguage()
		lang.Error = fmt.Errorf("test error")
		lang.resources = make(map[string]string, 0) // Empty map

		// When translate is called, it will:
		// 1. Find empty resources
		// 2. Call SetLocale(DefaultLocale)
		// 3. But SetLocale will return early because Error != nil (line 72-74)
		// 4. Resources remains empty
		// 5. Second nil check at line 161-163 returns ""
		result := lang.translate("month", 1)
		s.Empty(result)
	})

	s.Run("test normal flow after SetLocale loads successfully", func() {
		// Normal case where SetLocale successfully loads resources
		lang := NewLanguage()
		lang.resources = make(map[string]string, 0) // Start with empty
		result := lang.translate("month", 1)
		s.NotEmpty(result) // Should have loaded default locale successfully
	})
}

func (s *LanguageSuite) TestLanguage_relativeKey() {
	s.Run("nil language", func() {
		var lang *Language
		s.Equal("week", lang.relativeKey("week", "ago"))
	})

	s.Run("without relative resource", func() {
		s.Equal("week", NewLanguage().SetLocale("en").relativeKey("week", "ago"))
	})

	s.Run("with relative resource", func() {
		lang := NewLanguage().SetLocale("ru")
		s.Equal("week_relative", lang.relativeKey("week", "ago"))
		s.Equal("week_relative", lang.relativeKey("week", "after"))
		s.Equal("day", lang.relativeKey("day", "ago"))
	})

	s.Run("with phrase resource", func() {
		lang := NewLanguage().SetLocale("de")
		s.Equal("day_ago", lang.relativeKey("day", "ago"))
		s.Equal("day_from_now", lang.relativeKey("day", "from_now"))
		s.Equal("day", lang.relativeKey("day", "before"))
		s.Equal("week", lang.relativeKey("week", "ago"))
	})

	s.Run("phrase resource before relative resource", func() {
		lang := NewLanguage().SetResources(map[string]string{
			"day_ago":      "1 day|%d days",
			"day_relative": "1 day|%d days",
		})
		s.Equal("day_ago", lang.relativeKey("day", "ago"))
		s.Equal("day_relative", lang.relativeKey("day", "after"))
	})
}

// https://github.com/dromara/carbon/issues/353
func (s *LanguageSuite) TestDefaultLanguage() {
	s.Run("same instance per locale", func() {
		s.Same(defaultLanguage("en"), defaultLanguage("en"))
		s.NotSame(defaultLanguage("en"), defaultLanguage("zh-CN"))
	})

	s.Run("invalid locale", func() {
		lang := defaultLanguage("xxx")
		s.Error(lang.Error)
		s.NotSame(lang, defaultLanguage("xxx"))
	})

	s.Run("shared by carbon instances", func() {
		s.Same(Now().lang, Now().lang)
	})

	s.Run("customized language does not affect other instances", func() {
		lang := NewLanguage().SetLocale("en")
		lang.SetResources(map[string]string{
			"months": "Ⅰ|Ⅱ|Ⅲ|Ⅳ|Ⅴ|Ⅵ|Ⅶ|Ⅷ|Ⅸ|Ⅹ|Ⅺ|Ⅻ",
		})

		s.Equal("Ⅷ", Parse("2020-08-05").SetLanguage(lang).ToMonthString())
		s.Equal("August", Parse("2020-08-05").ToMonthString())
	})

	s.Run("default locale changed at runtime", func() {
		defer ResetDefault()

		SetDefault(Default{Locale: "zh-CN"})
		s.Equal("八月", Parse("2020-08-05").ToMonthString())

		ResetDefault()
		s.Equal("August", Parse("2020-08-05").ToMonthString())
	})

	s.Run("concurrent use", func() {
		var wg sync.WaitGroup
		results := make([]string, 8)
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				result := ""
				for k := 0; k < 100; k++ {
					result = Parse("2020-08-05").ToMonthString()
				}
				results[index] = result
			}(i)
		}
		wg.Wait()

		for _, result := range results {
			s.Equal("August", result)
		}
	})
}

// A word that mixes Latin letters with Cyrillic or Greek ones is a typo: the lookalike letter breaks
// search, sorting and spell checking, and parsing the text back.
func (s *LanguageSuite) TestLanguage_noMixedScriptWords() {
	entries, err := fs.ReadDir("lang")
	s.Require().NoError(err)
	for _, entry := range entries {
		bs, err := fs.ReadFile("lang/" + entry.Name())
		s.Require().NoError(err)
		resources := make(map[string]string)
		s.Require().NoError(json.Unmarshal(bs, &resources), entry.Name())
		for key, value := range resources {
			for _, word := range strings.FieldsFunc(value, func(r rune) bool { return !unicode.IsLetter(r) }) {
				hasLatin := strings.IndexFunc(word, func(r rune) bool { return unicode.Is(unicode.Latin, r) }) >= 0
				hasOther := strings.IndexFunc(word, func(r rune) bool {
					return unicode.Is(unicode.Cyrillic, r) || unicode.Is(unicode.Greek, r)
				}) >= 0
				s.False(hasLatin && hasOther, "%s %s: %q mixes Latin with Cyrillic or Greek letters", entry.Name(), key, word)
			}
		}
	}
}
