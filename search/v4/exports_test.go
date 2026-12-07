package search_test

import (
	"context"
	"math"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/search/v4"
)

// TestParamConstantsAreTheWireNames pins the URL parameter names a client
// sends for the search text, the page, the page size, the sort key and the
// sort direction.
func TestParamConstantsAreTheWireNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		got  string
		want string
	}{
		{"ParamQuery", search.ParamQuery, "q"},
		{"ParamPage", search.ParamPage, "page"},
		{"ParamPageSize", search.ParamPageSize, "page_size"},
		{"ParamSort", search.ParamSort, "sort"},
		{"ParamDir", search.ParamDir, "dir"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.name, tc.got, tc.want)
			}
		})
	}

	t.Run("no two parameters share a name", func(t *testing.T) {
		t.Parallel()

		seen := make(map[string]string, len(cases))
		for _, tc := range cases {
			if first, taken := seen[tc.got]; taken {
				t.Fatalf("%s and %s are both called %q", tc.name, first, tc.got)
			}

			seen[tc.got] = tc.name
		}
	})
}

// TestParamQueryCarriesTheSearchText shows the documented use of a reserved
// parameter: the value under ParamQuery is the search text of the Request.
func TestParamQueryCarriesTheSearchText(t *testing.T) {
	t.Parallel()

	params := url.Values{search.ParamQuery: {"standup"}}
	result, err := newNotesIndex(t, nil, search.NoEngine()).Search(
		context.Background(),
		search.Request{Query: params.Get(search.ParamQuery)},
	)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	if got := ids(result.Data); !reflect.DeepEqual(got, []string{"n3"}) {
		t.Fatalf("hits for %s=%q = %v, want [n3]", search.ParamQuery, params.Get(search.ParamQuery), got)
	}
}

// TestDefaultFieldWeightIsTheWeightOfAnUnweightedField pins that a static
// index publishes a field declared with Weight 0 at DefaultFieldWeight, that
// the published weight is what the ranking rule scores with, and that the
// constant is 1.0.
func TestDefaultFieldWeightIsTheWeightOfAnUnweightedField(t *testing.T) {
	t.Parallel()

	value := search.DefaultFieldWeight
	if value != 1.0 {
		t.Fatalf("DefaultFieldWeight = %v, want 1.0", value)
	}

	title := func(n Note) string { return n.Title }
	cases := []struct {
		name     string
		declared float64
		want     float64
	}{
		{"Weight 0 is published as the default", 0, search.DefaultFieldWeight},
		{"an explicit weight is kept", 0.2, 0.2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			spec := search.Spec[Note]{Fields: []search.Field[Note]{{Name: "title", Weight: tc.declared, Value: title}}}
			index, err := search.BuildStaticIndex(spec, []Note{{ID: "n1", Title: "Invoice"}}, func(n Note) string { return n.ID })
			if err != nil {
				t.Fatalf("BuildStaticIndex: %v", err)
			}

			published := index.Fields[0].Weight
			if published != tc.want {
				t.Fatalf("a field declared with Weight %v is published with weight %v, want %v", tc.declared, published, tc.want)
			}

			client := make([]search.Field[search.StaticItem], 0, len(index.Fields))
			for _, field := range index.Fields {
				client = append(client, search.Field[search.StaticItem]{
					Name: field.Name, Weight: field.Weight, Value: func(item search.StaticItem) string { return item.Fields[field.Name] },
				})
			}

			score, ok := search.ScoreTerms(search.Spec[search.StaticItem]{Fields: client}, index.Items[0], []string{"invoice"})
			if !ok || math.Abs(score-3*tc.want) > 1e-9 {
				t.Fatalf("a client scoring the published fields got %v, %v; want %v, true", score, ok, 3*tc.want)
			}
		})
	}
}

// TestDefaultSnippetRadiusIsTheWindowOfRadiusZero pins that a snippet asked
// with radius 0 keeps DefaultSnippetRadius characters on each side of the
// match, and that the constant is 60.
func TestDefaultSnippetRadiusIsTheWindowOfRadiusZero(t *testing.T) {
	t.Parallel()

	radius := search.DefaultSnippetRadius
	if radius != 60 {
		t.Fatalf("DefaultSnippetRadius = %d, want 60", radius)
	}

	text := strings.Repeat("x", 2*radius) + "needle" + strings.Repeat("y", 2*radius)
	want := []search.Segment{
		{Text: "…"},
		{Text: strings.Repeat("x", radius)},
		{Text: "needle", Marked: true},
		{Text: strings.Repeat("y", radius)},
		{Text: "…"},
	}
	cases := []struct {
		name   string
		window func() []search.Segment
	}{
		{"Snippet with radius 0", func() []search.Segment { return search.Snippet(text, "needle", 0) }},
		{"Snippet with the default radius", func() []search.Segment { return search.Snippet(text, "needle", radius) }},
		{"SnippetTerms with radius 0", func() []search.Segment { return search.SnippetTerms(text, []string{"needle"}, 0) }},
		{"SnippetTerms with the default radius", func() []search.Segment { return search.SnippetTerms(text, []string{"needle"}, radius) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.window(); !reflect.DeepEqual(got, want) {
				t.Fatalf("window = %+v, want %+v", got, want)
			}
		})
	}
}

// TestScoreTerms pins the ranking rule over terms the caller already split:
// no terms is no match, every term must match or the score is zero, and the
// score is the sum of each term's best weighted field score.
func TestScoreTerms(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		terms []string
		note  Note
		want  float64
		ok    bool
	}{
		{"no terms is no match", nil, Note{Title: "Invoice"}, 0, false},
		{"an exact match scores three times the weight", []string{"invoice"}, Note{Title: "Invoice"}, 3, true},
		{"a body match scores with the body weight", []string{"invoice"}, Note{Body: "invoice"}, 0.2 * 3, true},
		{"the terms are folded", []string{"INVOICE"}, Note{Title: "invoice"}, 3, true},
		{"the score sums the terms", []string{"big", "invoice"}, Note{Title: "Big Invoice"}, 2 + 2, true},
		{"an item without the term scores zero and does not match", []string{"invoice"}, Note{Title: "Holiday"}, 0, false},
		{"one missing term zeroes the whole score", []string{"big", "invoice"}, Note{Title: "Big"}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, ok := search.ScoreTerms(testSpec(), tc.note, tc.terms)
			if ok != tc.ok || math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("ScoreTerms(%q) = %v, %v; want %v, %v", tc.terms, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// TestScoreTermsIsDeterministic pins that two calls with equal specs, items
// and terms return the same positive score.
func TestScoreTermsIsDeterministic(t *testing.T) {
	t.Parallel()

	note := Note{Title: "Big Invoice", Body: "The March invoice for Acme"}
	terms := []string{"big", "invoice", "march"}
	first, ok := search.ScoreTerms(testSpec(), note, terms)
	second, okAgain := search.ScoreTerms(testSpec(), note, terms)
	if !ok || !okAgain || first != second || first <= 0 {
		t.Fatalf("ScoreTerms = %v, %v then %v, %v; want the same positive score and true twice", first, ok, second, okAgain)
	}
}

func TestProbeZeroWeight(t *testing.T) {
	title := func(n Note) string { return n.Title }
	spec := search.Spec[Note]{Fields: []search.Field[Note]{{Name: "title", Value: title}}}
	score, ok := search.ScoreTerms(spec, Note{Title: "Invoice"}, []string{"invoice"})
	t.Logf("PROBE ScoreTerms zero weight: score=%v ok=%v", score, ok)
	score, ok = search.Score(spec, search.Request{Query: "invoice"}, Note{Title: "Invoice"})
	t.Logf("PROBE Score zero weight: score=%v ok=%v", score, ok)
	index, err := search.New(spec, search.NoEngine(), notes())
	if err != nil {
		t.Fatal(err)
	}
	result, err := index.Search(context.Background(), search.Request{Query: "invoice"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PROBE Index.Search zero weight: total=%d ids=%v", result.TotalCount, ids(result.Data))
	static, err := search.BuildStaticIndex(spec, nil, func(n Note) string { return n.ID })
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PROBE BuildStaticIndex zero weight: fields=%+v", static.Fields)
}

func TestProbeEmptyTerm(t *testing.T) {
	score, ok := search.ScoreTerms(testSpec(), Note{Title: "Holiday"}, []string{""})
	t.Logf("PROBE empty term: score=%v ok=%v", score, ok)
	terms, _ := search.Tokenize(`"`)
	t.Logf("PROBE Tokenize quote: terms=%#v", terms)
	neg := search.Snippet(strings.Repeat("x", 200)+"needle", "needle", -1)
	t.Logf("PROBE negative radius: %d segments, first=%q", len(neg), neg[0].Text)
}
