package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jameymcelveen/zxcli/core"
)

func init() { core.Register("tfplan", runTFPlan) }

// zx tfplan only reads JSON that you already made with "terraform show -json".
// It never runs terraform or tofu, and it has no AI in it.

type tfPlanDoc struct {
	FormatVersion   string              `json:"format_version"`
	PlannedValues   json.RawMessage     `json:"planned_values"`
	ResourceChanges *[]tfResourceChange `json:"resource_changes"`
}

type tfResourceChange struct {
	Address string `json:"address"`
	Mode    string `json:"mode"`
	Change  struct {
		Actions []string `json:"actions"`
	} `json:"change"`
}

// tfChange is one resource and what the plan does to it.
type tfChange struct {
	Address string `json:"address"`
	Action  string `json:"action"`
}

// TFPlanSummary is the result of reading a plan.
type TFPlanSummary struct {
	Counts   map[string]int `json:"counts"`
	Destroys []tfChange     `json:"destroys"`
	Creates  []tfChange     `json:"creates"`
	Updates  []tfChange     `json:"updates"`
	Others   []tfChange     `json:"others,omitempty"`
}

var tfCountOrder = []string{"create", "update", "replace", "delete", "no-op"}

// classifyTFActions turns terraform's action list into one word.
func classifyTFActions(actions []string) string {
	switch strings.Join(actions, ",") {
	case "no-op":
		return "no-op"
	case "create":
		return "create"
	case "update":
		return "update"
	case "delete":
		return "delete"
	case "read":
		return "read"
	case "delete,create", "create,delete":
		return "replace"
	}
	if len(actions) == 0 {
		return "no-op"
	}
	return strings.Join(actions, "+")
}

// SummarisePlan reads the JSON from "terraform show -json <planfile>".
func SummarisePlan(data []byte) (*TFPlanSummary, error) {
	data = []byte(strings.TrimSpace(string(data)))
	if len(data) == 0 {
		return nil, errors.New("no input: pipe in the output of: terraform show -json <planfile>")
	}
	var doc tfPlanDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, errors.New("the input is not JSON. Make it with: terraform show -json <planfile> (a binary plan file cannot be read directly)")
	}
	if doc.ResourceChanges == nil && doc.FormatVersion == "" {
		return nil, errors.New("this JSON is not a terraform plan: it has no format_version or resource_changes. Make it with: terraform show -json <planfile>")
	}
	if doc.ResourceChanges == nil && len(doc.PlannedValues) == 0 {
		return nil, errors.New("this JSON is not a terraform plan (it may be state). Make it with: terraform show -json <planfile>")
	}
	s := &TFPlanSummary{Counts: map[string]int{}}
	for _, k := range tfCountOrder {
		s.Counts[k] = 0
	}
	if doc.ResourceChanges == nil {
		return s, nil
	}
	for _, rc := range *doc.ResourceChanges {
		action := classifyTFActions(rc.Change.Actions)
		ch := tfChange{Address: rc.Address, Action: action}
		switch action {
		case "read":
			continue // data sources being read are not changes
		case "create":
			s.Creates = append(s.Creates, ch)
		case "update":
			s.Updates = append(s.Updates, ch)
		case "delete", "replace":
			s.Destroys = append(s.Destroys, ch)
		case "no-op":
		default:
			s.Others = append(s.Others, ch)
		}
		s.Counts[action]++
	}
	return s, nil
}

func (s *TFPlanSummary) destroying() int { return s.Counts["delete"] + s.Counts["replace"] }

func runTFPlan(c *core.Context) error {
	fs := c.Flags()
	asJSON := fs.Bool("json", false, "print the summary as JSON")
	strict := fs.Bool("strict", false, "exit 1 if anything is deleted or replaced")
	pos, err := c.Parse(fs)
	if err != nil {
		return err
	}
	var in []byte
	switch len(pos) {
	case 0:
		if c.App.StdinTTY {
			return &core.UsageError{Msg: "give a plan file, or pipe one in: terraform show -json <planfile> | zx tfplan", Cmd: "tfplan"}
		}
		in, err = io.ReadAll(io.LimitReader(c.Stdin, 256<<20))
	case 1:
		in, err = os.ReadFile(pos[0])
	default:
		return &core.UsageError{Msg: "give one plan file, or pipe the JSON in", Cmd: "tfplan"}
	}
	if err != nil {
		return err
	}
	sum, err := SummarisePlan(in)
	if err != nil {
		return &core.UsageError{Msg: err.Error(), Cmd: "tfplan"}
	}
	if *asJSON {
		if err := c.JSON(sum); err != nil {
			return err
		}
	} else {
		printTFPlan(c, sum)
	}
	if *strict && sum.destroying() > 0 {
		return &core.ExitError{Code: 1}
	}
	return nil
}

func printTFPlan(c *core.Context, s *TFPlanSummary) {
	var parts []string
	for _, k := range tfCountOrder {
		parts = append(parts, fmt.Sprintf("%d %s", s.Counts[k], k))
	}
	c.Println("Plan: " + strings.Join(parts, ", "))
	list := func(title string, items []tfChange, mark string) {
		if len(items) == 0 {
			return
		}
		c.Printf("\n%s\n", c.App.Bold(title))
		for _, it := range items {
			note := ""
			if it.Action == "replace" {
				note = "  (destroyed, then created again)"
			}
			c.Printf("  %s %-8s %s%s\n", mark, it.Action, it.Address, note)
		}
	}
	list("DESTROYS", s.Destroys, "-")
	list("CREATES", s.Creates, "+")
	list("UPDATES", s.Updates, "~")
	list("OTHER", s.Others, "?")
	switch {
	case s.destroying() > 0:
		c.Printf("\n%d to destroy or replace. Read the DESTROYS list before you apply.\n", s.destroying())
	case len(s.Creates)+len(s.Updates)+len(s.Others) == 0:
		c.Println("\nNo changes.")
	default:
		c.Println("\nNothing is destroyed.")
	}
}
