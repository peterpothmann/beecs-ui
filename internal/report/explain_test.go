package report

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/beecs/model"
	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

// The explained steps must follow the systems of beecs' default model, in type and order.
// This test fails when beecs changes its model, so the explanation is updated with it.
func TestExplainStepsMatchModel(t *testing.T) {
	p := params.CustomParams{Parameters: params.Default()}
	var want []string
	for _, s := range model.Default(&p, app.New()).Systems.Systems() {
		want = append(want, typeName(s))
	}
	var got []string
	for _, s := range explainSteps {
		if s.system != "" {
			got = append(got, s.system)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("explained systems differ from model.Default\nexplained: %v\nmodel:     %v", got, want)
	}

	r, err := sim.NewRun(p, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, r.StepNames) {
		t.Fatalf("explained systems differ from the probed systems: %v", r.StepNames)
	}

	foraging := slices.IndexFunc(explainSteps, func(s explainStep) bool { return s.system == "Foraging" })
	var sub []string
	for _, s := range explainSteps[foraging+1:] {
		if s.system != "" {
			break
		}
		sub = append(sub, s.title)
	}
	if len(sub) != 8 {
		t.Fatalf("foraging must be explained in its 8 round steps, has %d: %v", len(sub), sub)
	}
}

// typeName returns the type name without package and pointer, e.g. "EggLaying".
func typeName(v any) string {
	n := fmt.Sprintf("%T", v)
	return n[strings.LastIndex(n, ".")+1:]
}

// Every step must give numbers without panicking, for days with and without detail.
func TestExplainNumbers(t *testing.T) {
	r, err := sim.NewRun(params.CustomParams{Parameters: params.Default()}, 2)
	if err != nil {
		t.Fatal(err)
	}
	for range 120 {
		r.Step()
	}
	for _, day := range []int{0, 1, 120} {
		steps := Explain(r.History(), day, &r.Params.Parameters)
		if len(steps) != len(explainSteps) {
			t.Fatalf("day %d: %d steps, want %d", day, len(steps), len(explainSteps))
		}
		for i, s := range steps {
			for _, line := range s.Lines {
				if strings.Contains(line, "NaN") || strings.Contains(line, "%!") {
					t.Errorf("day %d step %d %s: bad number in %q", day, i, s.Title, line)
				}
			}
			if day == 120 && !s.Setup && (s.Before == nil || s.After == nil) {
				t.Errorf("day 120 step %d %s: no states", i, s.Title)
			}
		}
	}
	if _, err := json.Marshal(Explain(r.History(), 120, &r.Params.Parameters)); err != nil {
		t.Fatal(err)
	}
}
