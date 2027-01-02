package carbon

import (
	"embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

//go:embed lang
var fs embed.FS

// localeCache caches parsed locale resources to avoid repeated file loading and JSON parsing
var localeCache sync.Map

// cachedResources holds the cached resources for each language.
type cachedResources struct {
	once      sync.Once
	resources map[string]string
	err       error
}

// defaultLanguages caches one ready-to-use Language per locale. The cached
// resources are never written to, so every Carbon can share the same instance.
var defaultLanguages sync.Map

// returns a shared Language for the given locale.
func defaultLanguage(locale string) *Language {
	if cached, exists := defaultLanguages.Load(locale); exists {
		return cached.(*Language)
	}
	lang := NewLanguage().SetLocale(locale)
	if lang.Error != nil {
		return lang
	}
	actual, _ := defaultLanguages.LoadOrStore(locale, lang)
	return actual.(*Language)
}

// Language defines a Language struct.
type Language struct {
	dir       string
	locale    string
	resources map[string]string
	shared    bool
	Error     error
	rw        *sync.RWMutex
}

// NewLanguage returns a new Language instance.
func NewLanguage() *Language {
	return &Language{
		dir:    "lang",
		locale: DefaultLocale,
		rw:     new(sync.RWMutex),
	}
}

// Copy returns a new copy of the current Language instance
func (lang *Language) Copy() *Language {
	if lang == nil {
		return nil
	}
	if lang.rw != nil {
		lang.rw.RLock()
		defer lang.rw.RUnlock()
	}

	newLang := &Language{
		dir:    lang.dir,
		locale: lang.locale,
		Error:  lang.Error,
		rw:     new(sync.RWMutex),
	}
	if lang.resources == nil {
		return newLang
	}

	// The cached resources are immutable, so a shared copy can stay shared.
	if lang.shared {
		newLang.resources, newLang.shared = lang.resources, true
		return newLang
	}

	newLang.resources = make(map[string]string, len(lang.resources))
	for k, v := range lang.resources {
		newLang.resources[k] = v
	}
	return newLang
}

// SetLocale sets language locale.
func (lang *Language) SetLocale(locale string) *Language {
	if lang == nil || lang.Error != nil {
		return lang
	}
	if locale == "" {
		lang.Error = ErrEmptyLocale()
		return lang
	}

	// Early return if locale hasn't changed and resources are already loaded
	lang.rw.RLock()
	if lang.locale == locale && lang.resources != nil && len(lang.resources) > 0 {
		lang.rw.RUnlock()
		return lang
	}
	lang.rw.RUnlock()

	// Keep the legacy Swedish locale code working with the ISO 639-1 filename.
	resourceLocale := locale
	if locale == "se" {
		resourceLocale = "sv"
	}
	fileName := lang.dir + "/" + resourceLocale + ".json"
	load, ok := localeCache.Load(fileName)
	if !ok {
		load, _ = localeCache.LoadOrStore(fileName, new(cachedResources))
	}
	entry := load.(*cachedResources)

	entry.once.Do(func() {
		bs, err := fs.ReadFile(fileName)
		if err != nil {
			entry.err = fmt.Errorf("%v: %w", ErrNotExistLocale(fileName), err)
			return
		}

		var resources map[string]string
		_ = json.Unmarshal(bs, &resources)
		entry.resources = resources
	})

	if entry.err != nil {
		// any string can be a locale name, so keeping the failed ones would let the cache grow without end
		localeCache.Delete(fileName)
		lang.Error = entry.err
		return lang
	}

	// Share the cached resources instead of copying them, and mark them shared so
	// that SetResources copies before it writes. This keeps the cache unmodified.
	lang.rw.Lock()
	lang.locale = locale
	lang.resources = entry.resources
	lang.shared = true
	lang.rw.Unlock()

	return lang
}

// SetResources sets language resources.
func (lang *Language) SetResources(resources map[string]string) *Language {
	if lang == nil || lang.Error != nil {
		return lang
	}
	if len(resources) == 0 {
		lang.Error = ErrEmptyResources()
		return lang
	}

	lang.rw.Lock()
	defer lang.rw.Unlock()

	// Copy on write: the resources may be shared with the cache or another instance.
	if lang.shared || lang.resources == nil {
		newResources := make(map[string]string, len(lang.resources)+len(resources))
		for k, v := range lang.resources {
			newResources[k] = v
		}
		lang.resources = newResources
		lang.shared = false
	}
	for k, v := range resources {
		lang.resources[k] = v
	}
	return lang
}

// returns the resource key of a unit inside the "ago", "from_now", "before" or "after" phrase.
// Languages whose nouns take another case in only some of the phrases, such as German
// "vor 3 Tagen" next to "3 Tage davor", can add "<unit>_<phrase>"; those whose nouns take
// another case in all of them, such as Russian "1 неделю назад", can add "<unit>_relative";
// the others fall back to "<unit>".
func (lang *Language) relativeKey(unit, phrase string) string {
	if lang == nil {
		return unit
	}
	lang.rw.RLock()
	defer lang.rw.RUnlock()
	if _, exists := lang.resources[unit+"_"+phrase]; exists {
		return unit + "_" + phrase
	}
	if _, exists := lang.resources[unit+"_relative"]; exists {
		return unit + "_relative"
	}
	return unit
}

// returns the CLDR plural category ("one", "few" or "other") of an integer count for
// the locales whose forms depend on the last digits of the count, or "" for the others.
func pluralCategory(locale string, n int64) string {
	switch locale {
	case "ru", "uk":
		if n%10 == 1 && n%100 != 11 {
			return "one"
		}
	case "pl":
		if n == 1 {
			return "one"
		}
	case "ar":
		// "two" for 2, "few" for 3-10 (mod 100), "many" for 11-99 (mod 100), else "other"
		switch r := n % 100; {
		case n == 2:
			return "two"
		case r >= 3 && r <= 10:
			return "few"
		case r >= 11:
			return "many"
		}
		return "other"
	default:
		return ""
	}
	if n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14) {
		return "few"
	}
	return "other"
}

// picks the form of a "1 x|2 xs|3 xs|4 xs|%d xs" resource for a plural category: the first
// form for "one", the second one for "few" and the last one for "other". The Arabic resources
// hold the five forms "one|two|few|many|other". The forms may start with a literal count,
// which is replaced by the actual one.
func translatePlural(locale string, slice []string, category, str string) string {
	form := slice[len(slice)-1]
	switch {
	case category == "one":
		form = slice[0]
	case locale == "ar" && len(slice) == 5:
		switch category {
		case "two":
			form = slice[1]
		case "few":
			form = slice[2]
		case "many":
			form = slice[3]
		}
	case category == "few":
		form = slice[1]
	}
	if strings.Contains(form, "%d") {
		return strings.Replace(form, "%d", str, 1)
	}
	form = strings.TrimLeft(form, "0123456789")
	if !strings.HasPrefix(form, " ") {
		form = " " + form
	}
	return str + form
}

// returns a translated string.
func (lang *Language) translate(unit string, value int64) string {
	if lang == nil || lang.resources == nil {
		return ""
	}

	lang.rw.RLock()
	resources, locale := lang.resources, lang.locale
	lang.rw.RUnlock()

	// If resources is empty, set default locale and retry
	if len(resources) == 0 {
		lang.SetLocale(DefaultLocale)
		lang.rw.RLock()
		resources, locale = lang.resources, lang.locale
		lang.rw.RUnlock()
	}
	if len(resources) == 0 {
		return ""
	}
	resource, exists := resources[unit]
	if !exists {
		return ""
	}
	slice := strings.Split(resource, "|")
	number := getAbsValue(value)
	str := strconv.FormatInt(value, 10)
	if len(slice) == 1 {
		return strings.Replace(slice[0], "%d", str, 1)
	}
	if category := pluralCategory(locale, number); number > 1 && category != "" {
		return translatePlural(locale, slice, category, str)
	}
	if int64(len(slice)) <= number {
		return strings.Replace(slice[len(slice)-1], "%d", str, 1)
	}
	if !strings.Contains(slice[number-1], "%d") && value < 0 {
		return "-" + slice[number-1]
	}
	return strings.Replace(slice[number-1], "%d", str, 1)
}
