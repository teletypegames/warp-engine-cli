package serializer_test

import (
	"testing"

	"git.teletypegames.org/engines/warp-engine-cli/app/cli"
	"git.teletypegames.org/engines/warp-engine-cli/app/domain"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
)

// parse declares fields on a new flag set and parses args into it.
func parse(t *testing.T, fields []cli.FieldFlag, args ...string) *pflag.FlagSet {
	t.Helper()
	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	cli.DeclareFields(flags, fields)
	assert.NoError(t, flags.Parse(args))
	return flags
}

func TestSoftwareSerializer_RequestToAttributes_OnlyChangedFlags(t *testing.T) {
	serializer := cli.SoftwareSerializer{}
	flags := parse(t, serializer.Fields(), "--title", "Pong", "--directory-name", "PONG")

	attributes, err := serializer.RequestToAttributes(flags)

	assert.NoError(t, err)
	assert.Equal(t, domain.Attributes{"title": "Pong", "directoryName": "PONG"}, attributes)
}

func TestSoftwareSerializer_RequestToAttributes_DataIsMergedUnderFlags(t *testing.T) {
	serializer := cli.SoftwareSerializer{}
	flags := parse(t, serializer.Fields(), "--data", `{"title":"Old","story":"Long"}`, "--title", "New")

	attributes, err := serializer.RequestToAttributes(flags)

	assert.NoError(t, err)
	assert.Equal(t, domain.Attributes{"title": "New", "story": "Long"}, attributes)
}

func TestSoftwareSerializer_ModelToTable_MapsFields(t *testing.T) {
	status := "released"
	table := cli.SoftwareSerializer{}.ModelToTable([]domain.SoftwareModel{{ID: 4, Name: "pong", Title: "Pong", Platform: "love", Status: &status}})

	assert.Equal(t, []string{"4", "pong", "Pong", "love", "released", "-", "-", "-"}, table.Rows[0])
}

func TestSoftwareSerializer_ModelToTable_ShowsTagsSortedByKey(t *testing.T) {
	table := cli.SoftwareSerializer{}.ModelToTable([]domain.SoftwareModel{{ID: 4, Tags: map[string]string{"origin": "adaptation", "content": "ai_assisted"}}})

	assert.Equal(t, "Tags", table.Headers[6])
	assert.Equal(t, "content=ai_assisted origin=adaptation", table.Rows[0][6])
}

func TestSoftwareSerializer_ModelToRecord_ShowsTags(t *testing.T) {
	record := cli.SoftwareSerializer{}.ModelToRecord(domain.SoftwareModel{ID: 4, Tags: map[string]string{"origin": "original"}})

	found := false
	for _, field := range record {
		if field.Name == "Tags" {
			found = true
			assert.Equal(t, "origin=original", field.Value)
		}
	}
	assert.True(t, found)
}

// parseTags declares the software fields and the --tag field on a new flag
// set and parses args into it.
func parseTags(t *testing.T, args ...string) *pflag.FlagSet {
	t.Helper()
	serializer := cli.SoftwareSerializer{}
	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	cli.DeclareFields(flags, serializer.Fields())
	serializer.DeclareTagField(flags)
	assert.NoError(t, flags.Parse(args))
	return flags
}

func TestSoftwareSerializer_RequestToAttributes_TagsSetAndRemove(t *testing.T) {
	flags := parseTags(t, "--tag", "origin=adaptation", "--tag", "content=")

	attributes, err := cli.SoftwareSerializer{}.RequestToAttributes(flags)

	assert.NoError(t, err)
	assert.Equal(t, domain.Attributes{"tags": map[string]any{"origin": "adaptation", "content": nil}}, attributes)
}

func TestSoftwareSerializer_RequestToAttributes_TagsMergeOverData(t *testing.T) {
	flags := parseTags(t, "--data", `{"tags":{"origin":"original","content":"handwritten"}}`, "--tag", "origin=adaptation")

	attributes, err := cli.SoftwareSerializer{}.RequestToAttributes(flags)

	assert.NoError(t, err)
	assert.Equal(t, domain.Attributes{"tags": map[string]any{"origin": "adaptation", "content": "handwritten"}}, attributes)
}

func TestSoftwareSerializer_RequestToAttributes_NoTagsNoTagsKey(t *testing.T) {
	attributes, err := cli.SoftwareSerializer{}.RequestToAttributes(parseTags(t, "--title", "Pong"))

	assert.NoError(t, err)
	assert.Equal(t, domain.Attributes{"title": "Pong"}, attributes)
}

func TestSoftwareSerializer_RequestToAttributes_BadTagsAreUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--tag", "origin"},
		{"--tag", "=original"},
		{"--tag", "origin=original,adaptation"},
		{"--tag", "origin=original", "--tag", "origin=adaptation"},
	} {
		_, err := cli.SoftwareSerializer{}.RequestToAttributes(parseTags(t, args...))

		assert.Equal(t, cli.ExitUsage, cli.ExitCode(err), args)
	}
}

// parseTagFilter declares the software filters and the --tag filter on a
// new flag set and parses args into it.
func parseTagFilter(t *testing.T, args ...string) *pflag.FlagSet {
	t.Helper()
	serializer := cli.SoftwareSerializer{}
	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	cli.DeclareFilters(flags, serializer.Filters())
	serializer.DeclareTagFilter(flags)
	assert.NoError(t, flags.Parse(args))
	return flags
}

func TestSoftwareSerializer_FlagsToFilter_TagsBecomeKeyValuePairs(t *testing.T) {
	flags := parseTagFilter(t, "--platform", "c64", "--tag", "origin=original", "--tag", "origin=adaptation", "--tag", "content=")

	filter, err := cli.SoftwareSerializer{}.FlagsToFilter(flags)

	assert.NoError(t, err)
	assert.Equal(t, domain.Filter{"platform": "c64", "tag": "origin:original,origin:adaptation,content:none"}, filter)
}

func TestSoftwareSerializer_FlagsToFilter_CommaSeparatedValues(t *testing.T) {
	filter, err := cli.SoftwareSerializer{}.FlagsToFilter(parseTagFilter(t, "--tag", "origin=original, adaptation"))

	assert.NoError(t, err)
	assert.Equal(t, domain.Filter{"tag": "origin:original,origin:adaptation"}, filter)
}

func TestSoftwareSerializer_FlagsToFilter_NoTagNoParameter(t *testing.T) {
	filter, err := cli.SoftwareSerializer{}.FlagsToFilter(parseTagFilter(t))

	assert.NoError(t, err)
	assert.Equal(t, domain.Filter{}, filter)
}

func TestSoftwareSerializer_FlagsToFilter_BadTagIsAUsageError(t *testing.T) {
	_, err := cli.SoftwareSerializer{}.FlagsToFilter(parseTagFilter(t, "--tag", "origin"))

	assert.ErrorContains(t, err, "KEY=VALUE")
	assert.Equal(t, cli.ExitUsage, cli.ExitCode(err))
}

func TestTagsText_EmptyIsADash(t *testing.T) {
	assert.Equal(t, "-", cli.TagsText(nil))
}

func TestSoftwareSerializer_ModelToTable_Empty(t *testing.T) {
	table := cli.SoftwareSerializer{}.ModelToTable([]domain.SoftwareModel{})

	assert.Empty(t, table.Rows)
	assert.NotEmpty(t, table.Headers)
}

func TestSoftwareSerializer_ModelToRecord_IDFirst(t *testing.T) {
	record := cli.SoftwareSerializer{}.ModelToRecord(domain.SoftwareModel{ID: 4, Name: "pong"})

	assert.Equal(t, "ID", record[0].Name)
	assert.Equal(t, "4", record[0].Value)
}
