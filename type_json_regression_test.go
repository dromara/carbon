package carbon_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/dromara/carbon/v2"
)

type jsonEscapedLayout string

func (jsonEscapedLayout) Layout() string { return "\u65e5\u671f:2006-01-02 \"15:04:05\"\\\t\n" }

type jsonEscapedFormat string

func (jsonEscapedFormat) Format() string { return "\u65e5\u671f:Y-m-d \"H:i:s\"\\\\\t\n" }

type jsonDateFormat string

func (jsonDateFormat) Format() string { return "Y-m-d H:i:s" }

type jsonYearLayout string

func (jsonYearLayout) Layout() string { return "2006" }

type jsonYearFormat string

func (jsonYearFormat) Format() string { return "Y" }

func TestJSONEscapedDateRoundTrip(t *testing.T) {
	previous := carbon.DefaultLayout
	carbon.DefaultLayout = jsonEscapedLayout("").Layout()
	t.Cleanup(func() { carbon.DefaultLayout = previous })
	c := carbon.Parse("2020-08-05 13:14:15", carbon.UTC)
	want := "\u65e5\u671f:2020-08-05 \"13:14:15\"\\\t\n"
	values := []struct {
		name   string
		source json.Marshaler
		target interface {
			json.Unmarshaler
			fmt.Stringer
		}
	}{
		{"Carbon", c, new(carbon.Carbon)},
		{"LayoutType", carbon.NewLayoutType[jsonEscapedLayout](c), new(carbon.LayoutType[jsonEscapedLayout])},
		{"FormatType", carbon.NewFormatType[jsonEscapedFormat](c), new(carbon.FormatType[jsonEscapedFormat])},
	}
	for _, value := range values {
		t.Run(value.name, func(t *testing.T) {
			data, err := json.Marshal(value.source)
			if err != nil {
				t.Fatal(err)
			}
			var text string
			if err := json.Unmarshal(data, &text); err != nil || text != want {
				t.Fatalf("JSON string = %q, %v; want %q", text, err, want)
			}
			if err := json.Unmarshal(data, value.target); err != nil {
				t.Fatal(err)
			}
			if got := value.target.String(); got != want {
				t.Fatalf("round trip = %q; want %q", got, want)
			}
		})
	}
}

func TestJSONDateStringDecoding(t *testing.T) {
	for _, input := range []struct {
		name, data, want string
		wantError        bool
	}{
		{"plain", `"2020-08-05 13:14:15"`, "2020-08-05 13:14:15", false},
		{"escaped", `"\u0032\u0030\u0032\u0030-08-05 13:14:15"`, "2020-08-05 13:14:15", false},
		{"empty", `""`, "", false},
		{"null", `null`, "", false},
		{"quoted null", `"null"`, "", false},
		{"number", `42`, "", true},
		{"invalid date", `"not a date"`, "", true},
	} {
		values := []interface {
			json.Unmarshaler
			fmt.Stringer
		}{new(carbon.Carbon), new(carbon.DateTime), new(carbon.FormatType[jsonDateFormat])}
		for _, value := range values {
			t.Run(fmt.Sprintf("%s/%T", input.name, value), func(t *testing.T) {
				err := json.Unmarshal([]byte(input.data), value)
				if (err != nil) != input.wantError {
					t.Fatalf("Unmarshal = %v; want error %v", err, input.wantError)
				}
				if !input.wantError && value.String() != input.want {
					t.Fatalf("decoded date = %q; want %q", value.String(), input.want)
				}
			})
		}
	}
}

func TestJSONUnmarshalRejectsMalformedStrings(t *testing.T) {
	values := []json.Unmarshaler{
		new(carbon.Carbon),
		new(carbon.LayoutType[jsonYearLayout]),
		new(carbon.FormatType[jsonDateFormat]),
	}
	for _, value := range values {
		t.Run(fmt.Sprintf("%T", value), func(t *testing.T) {
			if err := value.UnmarshalJSON([]byte(`"\q"`)); err == nil {
				t.Fatal("malformed JSON string was accepted")
			}
		})
	}
}

func TestJSONTimestampStringDecoding(t *testing.T) {
	for _, input := range []struct {
		name, data, want string
		wantError        bool
	}{
		{"number", `1596633255`, "1596633255", false},
		{"quoted number", `"1596633255"`, "1596633255", false},
		{"escaped", `"\u0031\u0035\u0039\u0036\u0036\u0033\u0033\u0032\u0035\u0035"`, "1596633255", false},
		{"empty", `""`, "0", false},
		{"null", `null`, "0", false},
		{"quoted null", `"null"`, "0", false},
		{"invalid number", `1.5`, "", true},
		{"invalid string", `"not a timestamp"`, "", true},
	} {
		values := []interface {
			json.Unmarshaler
			fmt.Stringer
		}{new(carbon.Timestamp), new(carbon.TimestampMilli), new(carbon.TimestampMicro), new(carbon.TimestampNano)}
		for _, value := range values {
			t.Run(fmt.Sprintf("%s/%T", input.name, value), func(t *testing.T) {
				err := json.Unmarshal([]byte(input.data), value)
				if (err != nil) != input.wantError {
					t.Fatalf("Unmarshal = %v; want error %v", err, input.wantError)
				}
				if !input.wantError && value.String() != input.want {
					t.Fatalf("decoded timestamp = %q; want %q", value.String(), input.want)
				}
				if err := value.UnmarshalJSON([]byte(`"\q"`)); err == nil {
					t.Fatal("malformed JSON string was accepted")
				}
			})
		}
	}
}

func TestJSONNumericYearCompatibility(t *testing.T) {
	previous := carbon.DefaultLayout
	carbon.DefaultLayout = "2006"
	t.Cleanup(func() { carbon.DefaultLayout = previous })
	for _, data := range []string{`2020`, `"2020"`} {
		values := []interface {
			json.Unmarshaler
			Year() int
		}{new(carbon.Carbon), new(carbon.LayoutType[jsonYearLayout]), new(carbon.FormatType[jsonYearFormat])}
		for _, value := range values {
			t.Run(fmt.Sprintf("%s/%T", data, value), func(t *testing.T) {
				if err := json.Unmarshal([]byte(data), value); err != nil {
					t.Fatal(err)
				}
				if got := value.Year(); got != 2020 {
					t.Fatalf("decoded year = %d; want 2020", got)
				}
			})
		}
	}
}

func TestJSONNullClearsReusedDates(t *testing.T) {
	var row struct {
		Layout carbon.LayoutType[jsonYearLayout]
		Format carbon.FormatType[jsonYearFormat]
		Stamp  carbon.Timestamp
	}
	if err := json.Unmarshal([]byte(`{"Layout":"2024","Format":"2024","Stamp":1704067200}`), &row); err != nil {
		t.Fatal(err)
	}
	const cleared = `{"Layout":null,"Format":null,"Stamp":null}`
	if err := json.Unmarshal([]byte(cleared), &row); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != cleared {
		t.Errorf("previous values survived null: %s", got)
	}
}

func TestJSONNullClearsCarbonParseError(t *testing.T) {
	var row struct{ V carbon.Carbon }
	if err := json.Unmarshal([]byte(`{"V":"oops"}`), &row); err == nil {
		t.Fatal("expected a parse error for the first record")
	}
	const cleared = `{"V":null}`
	if err := json.Unmarshal([]byte(cleared), &row); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != cleared {
		t.Errorf("got %s, want %s", got, cleared)
	}
}

func TestJSONTimestampLayouts(t *testing.T) {
	previous := carbon.DefaultLayout
	t.Cleanup(func() { carbon.DefaultLayout = previous })
	source := carbon.CreateFromTimestampNano(1596633255123456789)
	for _, tc := range []struct {
		layout, want string
		wantNano     int64
	}{
		{carbon.TimestampLayout, `"1596633255"`, 1596633255000000000},
		{carbon.TimestampMilliLayout, `"1596633255123"`, 1596633255123000000},
		{carbon.TimestampMicroLayout, `"1596633255123456"`, 1596633255123456000},
		{carbon.TimestampNanoLayout, `"1596633255123456789"`, 1596633255123456789},
	} {
		t.Run(tc.layout, func(t *testing.T) {
			carbon.DefaultLayout = tc.layout
			data, err := json.Marshal(source)
			if err != nil || string(data) != tc.want {
				t.Fatalf("Marshal = %s, %v; want %s", data, err, tc.want)
			}
			var got carbon.Carbon
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.TimestampNano() != tc.wantNano || got.CurrentLayout() != tc.layout {
				t.Fatalf("got %d with layout %q, want %d with %q", got.TimestampNano(), got.CurrentLayout(), tc.wantNano, tc.layout)
			}
			for _, invalid := range []string{`"1.5"`, `"9223372036854775808"`} {
				if err := json.Unmarshal([]byte(invalid), &got); err == nil {
					t.Errorf("accepted invalid timestamp %s", invalid)
				}
			}
		})
	}
}

type jsonMillisLayout string

func (jsonMillisLayout) Layout() string { return carbon.TimestampMilliLayout }

type jsonMillisFormat string

func (jsonMillisFormat) Format() string { return carbon.TimestampMilliFormat }

func TestJSONTimestampLayoutAndFormatTypes(t *testing.T) {
	for _, dst := range []interface {
		json.Unmarshaler
		TimestampNano() int64
		CurrentLayout() string
	}{new(carbon.LayoutType[jsonMillisLayout]), new(carbon.FormatType[jsonMillisFormat])} {
		if err := json.Unmarshal([]byte(`"-1"`), dst); err != nil {
			t.Errorf("%T: %v", dst, err)
			continue
		}
		if dst.TimestampNano() != -1000000 || dst.CurrentLayout() != carbon.TimestampMilliLayout {
			t.Errorf("%T: got %d with layout %q, want -1 ms", dst, dst.TimestampNano(), dst.CurrentLayout())
		}
	}
}
