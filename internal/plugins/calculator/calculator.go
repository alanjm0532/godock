// Package calculator provides the built-in arithmetic calculator plugin.
package calculator

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/alanjm0532/godock/internal/constants"
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"

	calculatorLocales "github.com/alanjm0532/godock/internal/plugins/calculator/locales"
	appstyle "github.com/alanjm0532/godock/internal/style"
	"github.com/alanjm0532/godock/pkg/plugin"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Plugin evaluates arithmetic expressions using the expr language.
type Calculator struct {
	mu      sync.Mutex
	win     *mygo.Window
	input   *ui.Signal[string]
	history *ui.Signal[[]calculation]
	nextID  uint64
}

type calculation struct {
	ID         uint64
	Expression string
	Result     string
}

type calculatorPayload struct {
	Expression string
}

func New() *Calculator {
	return &Calculator{
		input:   ui.NewSignal(""),
		history: ui.NewSignalFunc([]calculation{}, nil),
	}
}

func (p *Calculator) Manifest() plugin.Manifest {
	return plugin.Manifest{
		ID:               "calculator",
		Name:             calculatorLocales.CalculatorName(),
		Version:          "1.0.0",
		Description:      calculatorLocales.CalculatorDescription(),
		Priority:         constants.CalculatorPriority,
		SettingsPriority: constants.CalculatorSettingsPriority,
		SearchEmptyQuery: false,
	}
}

func (p *Calculator) Search(ctx context.Context, request plugin.SearchRequest) []plugin.Result {
	expression := request.Query
	tree, err := parser.Parse(expression)
	if err != nil {
		// Invalid expressions are ignored because calculator search is optional.
		//nolint:nilerr // an invalid expression is not a plugin failure
		return nil
	}
	if !isAllowedExpression(tree.Node) || isSingleNumber(tree.Node) {
		return nil
	}
	value, err := evaluate(expression)
	if err != nil {
		// Invalid expressions are ignored because calculator search is optional.
		//nolint:nilerr // an invalid expression is not a plugin failure
		return nil
	}
	return []plugin.Result{{
		ID:        expression,
		UniqueKey: expression,
		Display: plugin.Display{
			Mode:  plugin.DisplayModeSingleLine,
			Title: expression + " = " + strconv.FormatFloat(value, 'g', -1, 64),
			Icon:  icon(),
		},
		Index:      0,
		Executable: true,
		Payload:    calculatorPayload{Expression: expression},
	}}
}

func isAllowedExpression(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.IntegerNode, *ast.FloatNode:
		return true
	case *ast.UnaryNode:
		return (node.Operator == "+" || node.Operator == "-") && isAllowedExpression(node.Node)
	case *ast.BinaryNode:
		switch node.Operator {
		case "+", "-", "*", "/", "%":
			return isAllowedExpression(node.Left) && isAllowedExpression(node.Right)
		default:
			return false
		}
	default:
		return false
	}
}

func isSingleNumber(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.IntegerNode, *ast.FloatNode:
		return true
	case *ast.UnaryNode:
		return (node.Operator == "+" || node.Operator == "-") && isSingleNumber(node.Node)
	default:
		return false
	}
}

func (p *Calculator) Execute(ctx context.Context, request plugin.ExecuteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, ok := plugin.PayloadAs[calculatorPayload](request.Result)
	if !ok {
		return fmt.Errorf("calculator result has invalid payload")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.input.Set(payload.Expression)
	p.openWindow()
	p.calculate()
	return nil
}

func (p *Calculator) OpenWindow() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.openWindow()
}

func (p *Calculator) openWindow() {
	if p.win == nil {
		p.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           calculatorLocales.CalculatorName(),
			Width:           calculatorWindowWidth,
			Height:          calculatorWindowMinHeight,
			MinHeight:       calculatorWindowMinHeight,
			BackgroundColor: appstyle.WindowBackground,
			Content:         appstyle.View(p.view),
		})
		p.win.OnClose(func(e *mygo.CloseEvent) {
			if e.Quitting {
				return
			}
			e.PreventDefault()
			p.win.Hide()
		})
	}
	p.win.Show()
	p.resizeWindow()
}

func (p *Calculator) view() {
	ui.Column().Style(calculatorPageStyle).Children(func() {
		ui.Box().Style(calculatorHistoryBoxStyle).Children(func() {
			ui.List(p.history, func(item calculation) uint64 { return item.ID }, p.historyRow).
				RowStyle(calculatorHistoryRowStyle).RowHeight(calculatorHistoryHeight).FollowEnd().Style(calculatorHistoryStyle)
		})
		ui.Row().Style(calculatorInputRowStyle).Children(func() {
			ui.TextInput(p.input).Placeholder(calculatorLocales.Catalog.Say("calculatorFormula", nil)).OnSubmit(p.calculate).
				Style(calculatorInputStyle).Label(calculatorLocales.Catalog.Say("calculatorFormula", nil)).Focus()
			ui.Button(calculatorLocales.Catalog.Say("clearButton", nil)).Style(calculatorClearButtonStyle).Label(calculatorLocales.Catalog.Say("clearHistory", nil)).OnClick(p.clearHistory)
			ui.Button("=").Style(calculatorSubmitButtonStyle).OnClick(p.calculate)
		})
	})
}

func (p *Calculator) historyRow(item calculation, _ ui.ListRow) {
	ui.Row().Style(calculatorHistoryEntryRowStyle).Children(func() {
		ui.Show(func() bool { return p.latestCalculationID() == item.ID }, func() {
			ui.Box().Style(calculatorLatestMarkerStyle)
		})
		ui.Column().Style(calculatorEntryStyle).Children(func() {
			ui.Text(item.Expression).Style(calculatorExpressionStyle)
			ui.Text("= " + item.Result).Style(calculatorResultStyle)
		})
	})
}

func (p *Calculator) latestCalculationID() uint64 {
	items := p.history.Get()
	if len(items) == 0 {
		return 0
	}
	return items[len(items)-1].ID
}

func (p *Calculator) calculate() {
	expression := strings.TrimSpace(p.input.Peek())
	if expression == "" {
		return
	}
	result, err := evaluateExpression(expression)
	if err != nil {
		ui.Current().Toast(calculatorLocales.Catalog.Say("calculationError", nil))
		return
	}
	p.nextID++
	items := make([]calculation, 0, len(p.history.Peek())+1)
	items = append(items, p.history.Peek()...)
	items = append(items, calculation{ID: p.nextID, Expression: expression, Result: formatResult(result)})
	if len(items) > 10 {
		items = items[len(items)-10:]
	}
	p.history.Set(items)
	p.resizeWindow()
}

func (p *Calculator) clearHistory() {
	p.history.Set([]calculation{})
	p.resizeWindow()
}

func (p *Calculator) resizeWindow() {
	if p.win == nil {
		return
	}
	height := min(max(calculatorWindowBaseHeight+len(p.history.Peek())*calculatorHistoryHeight, calculatorWindowMinHeight), calculatorWindowMaxHeight)
	p.win.SetSize(calculatorWindowWidth, height)
}

// evaluate uses expr for parsing and evaluation after the expression has been
// restricted to the calculator's arithmetic syntax.
func evaluate(input string) (float64, error) {
	result, err := expr.Eval(input, nil)
	if err != nil {
		return 0, err
	}
	return formatNumber(result)
}

func evaluateExpression(input string) (any, error) {
	return expr.Eval(input, nil)
}

func formatResult(result any) string {
	switch value := result.(type) {
	case float32:
		return strconv.FormatFloat(float64(value), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(value, 'g', -1, 64)
	default:
		return fmt.Sprint(result)
	}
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
