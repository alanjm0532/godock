// Package calculator provides the built-in arithmetic calculator plugin.
package calculator

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/expr-lang/expr"

	calculatorLocales "github.com/alanjm0532/godock/internal/plugins/calculator/locales"
	"github.com/alanjm0532/godock/pkg/plugin"
)

// Plugin evaluates search queries using the expr language.
type Plugin struct{}

func New() *Plugin { return &Plugin{} }

func (p *Plugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:          "calculator",
		Name:        calculatorLocales.CalculatorName(),
		Version:     "1.0.0",
		Description: calculatorLocales.CalculatorDescription(),
		Priority:    200,
		Enabled:     true,
	}
}

func (p *Plugin) Search(ctx context.Context, request plugin.SearchRequest, sink plugin.ResultSink) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	expression := strings.TrimSpace(request.Query)
	if expression == "" {
		return nil
	}
	value, err := evaluate(expression)
	if err != nil {
		// Invalid expressions are ignored because calculator search is optional.
		//nolint:nilerr // an invalid expression is not a plugin failure
		return nil
	}
	priority := p.Manifest().Priority

	sink.Add(plugin.Result{
		ID:        expression,
		UniqueKey: expression,
		Display: plugin.Display{
			Mode:  plugin.DisplayModeSingleLine,
			Title: expression + " = " + strconv.FormatFloat(value, 'g', -1, 64),
			Icon:  icon(),
		},
		Score: plugin.ScoreWithPriority(calculatorScore(value), priority),
	})
	return nil
}

func (p *Plugin) Execute(context.Context, plugin.ExecuteRequest) error {
	return fmt.Errorf("calculator results do not have actions")
}

// evaluate uses expr for parsing and evaluation. The calculator has no
// environment, so expressions that reference variables are rejected by expr.
func evaluate(input string) (float64, error) {
	result, err := expr.Eval(input, nil)
	if err != nil {
		return 0, err
	}
	return formatNumber(result)
}

func formatNumber(result any) (float64, error) {
	switch value := result.(type) {
	case int:
		return float64(value), nil
	case int64:
		return float64(value), nil
	case float32:
		return float64(value), nil
	case float64:
		return value, nil
	default:
		return 0, fmt.Errorf("unsupported calculator result type: %T", result)
	}
}

func calculatorScore(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return -100
	}
	return 100
}
