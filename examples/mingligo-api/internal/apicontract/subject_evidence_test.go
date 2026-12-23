package apicontract

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/ml8s/mingligo/pkg/evidence"
)

func subjectEnums(root *jsonschema.Schema) [][]string {
	sets := make([][]string, 0)
	walkOutputSchema(root, func(schema *jsonschema.Schema) {
		evidence := schema.Properties["evidence"]
		if evidence == nil || evidence.Items == nil {
			return
		}
		subject := evidence.Items.Properties["subject"]
		if subject == nil || len(subject.Enum) == 0 {
			return
		}
		values := make([]string, 0, len(subject.Enum))
		for _, value := range subject.Enum {
			text, ok := value.(string)
			if !ok {
				return
			}
			values = append(values, text)
		}
		sets = append(sets, values)
	})
	return sets
}

func sortedCopy(values []string) []string {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	return sorted
}

func TestSubjectEvidenceEnumsMatchRegistry(t *testing.T) {
	expected := map[string]evidence.SubjectOutput{
		"bazhai_chart":     evidence.SubjectOutputBazhaiChart,
		"bazhai_layout":    evidence.SubjectOutputBazhaiLayout,
		"huangli_days":     evidence.SubjectOutputHuangliDays,
		"liuyao_chart":     evidence.SubjectOutputLiuyaoChart,
		"qimen_chart":      evidence.SubjectOutputQimenChart,
		"xuankong_chart":   evidence.SubjectOutputXuankongChart,
		"xuankong_liunian": evidence.SubjectOutputXuankongYear,
		"ziwei_chart":      evidence.SubjectOutputZiweiChart,
	}
	schemas, err := MethodSchemas()
	if err != nil {
		t.Fatalf("MethodSchemas: %v", err)
	}
	actual := make(map[string][][]string)
	for _, schema := range schemas {
		var root jsonschema.Schema
		if err := json.Unmarshal(schema.Output, &root); err != nil {
			t.Fatalf("decode %s output schema: %v", schema.Name, err)
		}
		if sets := subjectEnums(&root); len(sets) != 0 {
			actual[schema.Name] = sets
		}
	}
	actualNames := make([]string, 0, len(actual))
	for name := range actual {
		actualNames = append(actualNames, name)
	}
	expectedNames := make([]string, 0, len(expected))
	for name := range expected {
		expectedNames = append(expectedNames, name)
	}
	slices.Sort(actualNames)
	slices.Sort(expectedNames)
	if !reflect.DeepEqual(actualNames, expectedNames) {
		t.Fatalf("methods with subject evidence=%v, want %v", actualNames, expectedNames)
	}

	for name, output := range expected {
		want, err := evidence.SubjectKeysForOutput(output)
		if err != nil {
			t.Fatalf("registry keys for %q: %v", output, err)
		}
		want = sortedCopy(want)
		sets := actual[name]
		if len(sets) == 0 {
			t.Fatalf("%s has no subject enum", name)
		}
		for index, got := range sets {
			got = sortedCopy(got)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s enum[%d]=%v, want %v", name, index, got, want)
			}
		}
	}
}
