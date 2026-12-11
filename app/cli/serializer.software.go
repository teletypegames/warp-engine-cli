package cli

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"git.teletypegames.org/engines/warp-engine-cli/app/domain"
	"github.com/spf13/pflag"
)

// SoftwareSerializer turns the flags of the software commands into the
// API's terms and the softwares into tables and records.
type SoftwareSerializer struct{}

// SoftwareSorts are the orders "software list --sort" takes.
var SoftwareSorts = []string{"title", "name", "createdAt", "updatedAt"}

// Filters are the filter flags of "software list".
func (s SoftwareSerializer) Filters() []FilterFlag {
	return []FilterFlag{
		{Flag: "name", Key: "name", Usage: "name contains"},
		{Flag: "title", Key: "title", Usage: "title contains"},
		{Flag: "author", Key: "author", Usage: "author contains"},
		{Flag: "platform", Key: "platform", Usage: "platform is"},
		{Flag: "status", Key: "status", Usage: "status key is"},
		{Flag: "category", Key: "category", Usage: "category key is"},
		{Flag: "highlighted", Key: "highlighted", Usage: "highlighted or not", Bool: true},
		{Flag: "query", Key: "q", Usage: "title or name contains"},
	}
}

// Fields are the field flags of "software create" and "software update".
func (s SoftwareSerializer) Fields() []FieldFlag {
	return []FieldFlag{
		{Flag: "name", Key: "name", Usage: "internal name, unique: a-z, 0-9 and dashes"},
		{Flag: "title", Key: "title", Usage: "display name"},
		{Flag: "author", Key: "author", Kind: KindNullable, Usage: "who made it"},
		{Flag: "desc", Key: "desc", Kind: KindNullable, Usage: "short description"},
		{Flag: "story", Key: "story", Kind: KindNullable, Usage: "long description"},
		{Flag: "license", Key: "license", Kind: KindNullable, Usage: "licence"},
		{Flag: "platform", Key: "platform", Usage: "platform, one of the server's"},
		{Flag: "status", Key: "status", Kind: KindNullable, Usage: "a status key (see \"status list\")"},
		{Flag: "category", Key: "category", Kind: KindNullable, Usage: "a category key; a new word is registered for review"},
		{Flag: "highlighted", Key: "highlighted", Kind: KindBool, Usage: "show it first in the stores"},
		{Flag: "directory-name", Key: "directoryName", Kind: KindNullable, Usage: "file name in a directory feed (A-Z, 0-9, -)"},
		{Flag: "forks-allowed", Key: "forksAllowed", Kind: KindBool, Usage: "let the developer tools offer a fork (needs a public source link)"},
		{Flag: "fork-of-engine", Key: "forkOfEngine", Kind: KindNullable, Usage: "for a fork: the parent engine's base URL"},
		{Flag: "fork-of-name", Key: "forkOfName", Kind: KindNullable, Usage: "for a fork: the parent's name on its engine"},
		{Flag: "fork-of-version", Key: "forkOfVersion", Kind: KindNullable, Usage: "for a fork: the parent's version"},
		{Flag: "fork-of-repo", Key: "forkOfRepo", Kind: KindNullable, Usage: "for a fork: the parent's source repository"},
	}
}

// ScaffoldFields are the field flags of "software scaffold". The
// --fork-of-… flags have keys under "forkOf." and
// [SoftwareSerializer.ScaffoldToAttributes] gathers them into the forkOf
// object.
func (s SoftwareSerializer) ScaffoldFields() []FieldFlag {
	return []FieldFlag{
		{Flag: "name", Key: "name", Usage: "software and repository name: a-z, 0-9 and dashes"},
		{Flag: "title", Key: "title", Usage: "display name"},
		{Flag: "platform", Key: "platform", Usage: "platform, one of the server's"},
		{Flag: "app", Key: "app", Usage: "the platform's app variant (golang: cli or gui); default: the platform's default"},
		{Flag: "category", Key: "category", Kind: KindNullable, Usage: "a category key"},
		{Flag: "description", Key: "description", Kind: KindNullable, Usage: "short description"},
		{Flag: "license", Key: "license", Kind: KindNullable, Usage: "licence"},
		{Flag: "fork-of-engine", Key: forkOfPrefix + "engine", Usage: "fork a software: the parent engine's base URL"},
		{Flag: "fork-of-name", Key: forkOfPrefix + "name", Usage: "fork a software: the parent's name on its engine"},
		{Flag: "fork-of-version", Key: forkOfPrefix + "version", Usage: "fork a software: the parent's version"},
		{Flag: "fork-of-repo", Key: forkOfPrefix + "repo", Usage: "fork a software: the parent's source repository"},
	}
}

// forkOfPrefix marks the scaffold field keys that belong in the forkOf
// object.
const forkOfPrefix = "forkOf."

// ScaffoldToAttributes reads the field flags of "software scaffold" and
// moves the --fork-of-… values into the forkOf object, merged over a forkOf
// object given in --data.
func (s SoftwareSerializer) ScaffoldToAttributes(flags *pflag.FlagSet) (domain.Attributes, error) {
	attributes, err := FieldsToAttributes(flags, s.ScaffoldFields())
	if err != nil {
		return nil, err
	}
	fork_of := map[string]any{}
	if given, ok := attributes["forkOf"].(map[string]any); ok {
		fork_of = given
	}
	found := false
	for key, value := range attributes {
		if strings.HasPrefix(key, forkOfPrefix) {
			fork_of[strings.TrimPrefix(key, forkOfPrefix)] = value
			delete(attributes, key)
			found = true
		}
	}
	if found {
		attributes["forkOf"] = fork_of
	}
	return attributes, nil
}

// TagFlag is the repeatable flag of the named tags, KEY=VALUE: a filter of
// "software list" and a field of "software create" and "software update".
const TagFlag = "tag"

// tagFilterKey is the query parameter of the named tag filter.
const tagFilterKey = "tag"

// tagNone is the value of the tag filter that matches a software without a
// value for that tag.
const tagNone = "none"

// DeclareTagFilter adds the --tag filter of "software list".
func (s SoftwareSerializer) DeclareTagFilter(flags *pflag.FlagSet) {
	flags.StringArray(TagFlag, nil, "named tag is, KEY=VALUE, repeatable; values of one key (repeated or comma-separated) match any, several keys must all match; KEY= or KEY=none: no value")
}

// DeclareTagField adds the --tag field of "software create" and "software
// update".
func (s SoftwareSerializer) DeclareTagField(flags *pflag.FlagSet) {
	flags.StringArray(TagFlag, nil, "set a named tag, KEY=VALUE, repeatable; KEY= removes it")
}

// FlagsToFilter reads the filter flags of "software list". The --tag
// values become the tag parameter, key:value pairs joined by commas
// (origin:original,origin:adaptation,content:none). A --tag without
// KEY=VALUE is a [*UsageError].
func (s SoftwareSerializer) FlagsToFilter(flags *pflag.FlagSet) (domain.Filter, error) {
	filter := FlagsToFilter(flags, s.Filters())
	pairs, err := tagPairs(flags)
	if err != nil {
		return nil, err
	}
	conditions := []string{}
	for _, pair := range pairs {
		for _, value := range strings.Split(pair[1], ",") {
			value = strings.TrimSpace(value)
			if value == "" {
				value = tagNone
			}
			conditions = append(conditions, pair[0]+":"+value)
		}
	}
	if len(conditions) > 0 {
		filter[tagFilterKey] = strings.Join(conditions, ",")
	}
	return filter, nil
}

// RequestToAttributes reads the field flags of create and update. The --tag
// values go into the tags object, merged over a tags object given in
// --data; KEY= sends null, which removes the tag. A --tag without
// KEY=VALUE, with a comma in its value or naming a key twice is a
// [*UsageError].
func (s SoftwareSerializer) RequestToAttributes(flags *pflag.FlagSet) (domain.Attributes, error) {
	attributes, err := FieldsToAttributes(flags, s.Fields())
	if err != nil {
		return nil, err
	}
	pairs, err := tagPairs(flags)
	if err != nil || len(pairs) == 0 {
		return attributes, err
	}
	tags := map[string]any{}
	if given, ok := attributes["tags"].(map[string]any); ok {
		tags = given
	}
	seen := map[string]bool{}
	for _, pair := range pairs {
		key, value := pair[0], pair[1]
		if seen[key] {
			return nil, &UsageError{Err: fmt.Errorf("--%s names %s twice: a software has one value per tag", TagFlag, key)}
		}
		seen[key] = true
		if strings.Contains(value, ",") {
			return nil, &UsageError{Err: fmt.Errorf("--%s %s=%s: a software has one value per tag", TagFlag, key, value)}
		}
		if value == "" {
			tags[key] = nil
		} else {
			tags[key] = value
		}
	}
	attributes["tags"] = tags
	return attributes, nil
}

// tagPairs reads the --tag flags as key and value pairs, in the order given.
// The flag is optional: a flag set without it gives none.
func tagPairs(flags *pflag.FlagSet) ([][2]string, error) {
	if flags.Lookup(TagFlag) == nil || !flags.Changed(TagFlag) {
		return nil, nil
	}
	texts, err := flags.GetStringArray(TagFlag)
	if err != nil {
		return nil, err
	}
	pairs := make([][2]string, 0, len(texts))
	for _, text := range texts {
		key, value, ok := strings.Cut(text, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, &UsageError{Err: fmt.Errorf("--%s takes KEY=VALUE, not %q", TagFlag, text)}
		}
		pairs = append(pairs, [2]string{key, strings.TrimSpace(value)})
	}
	return pairs, nil
}

// TagsText renders named tags as KEY=VALUE words sorted by key
// ("content=ai_assisted origin=adaptation"), or "-" when there are none.
func TagsText(tags map[string]string) string {
	if len(tags) == 0 {
		return "-"
	}
	keys := make([]string, 0, len(tags))
	for key := range tags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	words := make([]string, 0, len(keys))
	for _, key := range keys {
		words = append(words, key+"="+tags[key])
	}
	return strings.Join(words, " ")
}

// ModelToTable renders softwares as a table: ID, name, title, platform,
// status, category, tags ([TagsText]), highlighted.
func (s SoftwareSerializer) ModelToTable(softwares []domain.SoftwareModel) Table {
	table := Table{Headers: []string{"ID", "Name", "Title", "Platform", "Status", "Category", "Tags", "Highlighted"}}
	for _, software := range softwares {
		table.Rows = append(table.Rows, []string{
			strconv.Itoa(software.ID), software.Name, Truncate(software.Title, 40), software.Platform,
			Text(software.Status), Text(software.Category), TagsText(software.Tags), Flag(software.Highlighted),
		})
	}
	return table
}

// ModelToRecord renders one software with every field, and a count of the
// included releases, images and links when they were asked for.
func (s SoftwareSerializer) ModelToRecord(software domain.SoftwareModel) Record {
	record := Record{
		{Name: "ID", Value: strconv.Itoa(software.ID)},
		{Name: "Name", Value: software.Name},
		{Name: "Title", Value: software.Title},
		{Name: "Platform", Value: software.Platform},
		{Name: "Author", Value: Text(software.Author)},
		{Name: "Status", Value: Text(software.Status)},
		{Name: "Category", Value: Text(software.Category)},
		{Name: "Tags", Value: TagsText(software.Tags)},
		{Name: "Highlighted", Value: Flag(software.Highlighted)},
		{Name: "Directory name", Value: Text(software.DirectoryName)},
		{Name: "Forks allowed", Value: YesNo(software.ForksAllowed)},
		{Name: "Fork of engine", Value: Text(software.ForkOfEngine)},
		{Name: "Fork of name", Value: Text(software.ForkOfName)},
		{Name: "Fork of version", Value: Text(software.ForkOfVersion)},
		{Name: "Fork of repo", Value: Text(software.ForkOfRepo)},
		{Name: "License", Value: Text(software.License)},
		{Name: "Description", Value: Text(software.Desc)},
		{Name: "Story", Value: Text(software.Story)},
		{Name: "Created", Value: Text(software.CreatedAt)},
		{Name: "Updated", Value: Text(software.UpdatedAt)},
	}
	for _, release := range software.Releases {
		record = append(record, Field{Name: "Release", Value: "#" + strconv.Itoa(release.ID) + " " + release.Version + " (" + release.Channel + ", " + strconv.Itoa(len(release.Assets)) + " files)"})
	}
	for _, image := range software.Images {
		value := "#" + strconv.Itoa(image.ID) + " " + Text(image.URL)
		if image.IsDefault {
			value += " (default)"
		}
		record = append(record, Field{Name: "Image", Value: value})
	}
	for _, link := range software.Links {
		record = append(record, Field{Name: "Link", Value: link.Label + ": " + link.URL})
	}
	keys := make([]string, 0, len(software.Extras))
	for key := range software.Extras {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		record = append(record, Field{Name: "Extra " + key, Value: JSONText(software.Extras[key])})
	}
	return record
}

// ScaffoldToRecord renders the answer of a scaffold: the software, the
// repository's URLs, the CI repository and the warnings.
func (s SoftwareSerializer) ScaffoldToRecord(scaffold domain.ScaffoldModel) Record {
	record := Record{
		{Name: "ID", Value: strconv.Itoa(scaffold.Software.ID)},
		{Name: "Name", Value: scaffold.Software.Name},
		{Name: "Title", Value: scaffold.Software.Title},
		{Name: "Platform", Value: scaffold.Software.Platform},
		{Name: "CI repository", Value: Number(scaffold.CiRepositoryID)},
	}
	for _, key := range []string{"htmlUrl", "cloneUrl", "sshUrl", "fullName"} {
		if value, ok := scaffold.Repository[key]; ok {
			record = append(record, Field{Name: "Repository " + key, Value: JSONText(value)})
		}
	}
	for _, warning := range scaffold.Warnings {
		record = append(record, Field{Name: "Warning", Value: warning})
	}
	return record
}
