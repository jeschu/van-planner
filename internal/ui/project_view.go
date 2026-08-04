package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	. "github.com/jens/van-planner/internal/logger"
	"github.com/jens/van-planner/internal/model"
)

const (
	wKosten = 20
	wName   = 40
)

var (
	logger = NewLogger("ui")
)

type ProjectView struct {
	project          *model.Project
	cursorIndex      int
	viewport         viewport.Model
	width            int
	height           int
	horizontalOffset int
}

func NewProjectView(project *model.Project) *ProjectView {
	return &ProjectView{project: project, viewport: viewport.New(80, 20)}
}

func (p *ProjectView) Init() tea.Cmd {
	return nil
}

func (p *ProjectView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "j", "down":
			if len(p.project.Products) > 0 {
				p.cursorIndex = (p.cursorIndex + 1) % len(p.project.Products)
			}
		case "k", "up":
			if len(p.project.Products) > 0 {
				p.cursorIndex = (p.cursorIndex - 1 + len(p.project.Products)) % len(p.project.Products)
			}
		case " ":
			if len(p.project.Products) > 0 {
				p.toggleProductCompleted(p.cursorIndex)
			}
		case "left":
			if p.horizontalOffset > 0 {
				p.horizontalOffset--
			}
		case "right":
			p.horizontalOffset++
		}

	case tea.WindowSizeMsg:
		p.width = msg.Width
		p.height = msg.Height
		p.viewport.Width = msg.Width
		p.viewport.Height = msg.Height - 10
	}

	p.viewport.SetContent(p.renderContent())
	p.scrollViewport()

	return p, nil
}

func (p *ProjectView) View() string {
	return "\n" + p.viewport.View()
}

func (p *ProjectView) renderContent() string {
	var sb strings.Builder

	sb.WriteString(p.renderTableHeader())
	sb.WriteString("\n")

	categoryProducts := make(map[string][]model.Product)
	for _, product := range p.project.Products {
		categoryProducts[product.Category] = append(categoryProducts[product.Category], product)
	}

	for _, category := range p.project.Categories {
		products, exists := categoryProducts[category]
		if !exists || len(products) == 0 {
			continue
		}

		sb.WriteString(p.renderCategory(category, products))
	}

	sb.WriteString(p.renderTotalSum())

	return sb.String()
}

func (p *ProjectView) renderCategory(category string, products []model.Product) string {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString(categoryStyle.Render(category))
	sb.WriteString("\n")

	categorySumEstimated := 0.0
	categorySumActual := 0.0

	for i, product := range products {
		cursor := "  "
		if i+p.getProductStartIndex(category) == p.cursorIndex {
			cursor = cursorStyle.Render("> ")
		}

		name := product.Name
		estimatedCost := product.EstimatedCost
		actualCost := product.ActualCost
		if product.Count != nil && *product.Count > 1 {
			count := *product.Count
			name = fmt.Sprintf("%dx %s", count, name)
			estimatedCost *= float64(count)
			actualCost *= float64(count)
		}

		sb.WriteString(cursor)
		sb.WriteString(pad(name, wName))
		sb.WriteString(" ")
		sb.WriteString(money(estimatedCost, wKosten))
		sb.WriteString(" ")
		sb.WriteString(money(actualCost, wKosten))
		sb.WriteString(" ")
		sb.WriteString(linkStyle.Render(pad(product.ShopLink, p.width-wName-wKosten-wKosten-3)))
		sb.WriteString("\n")

		categorySumEstimated += estimatedCost
		categorySumActual += actualCost
	}

	sb.WriteString(p.renderSumRow(categorySumEstimated, categorySumActual))

	return sb.String()
}

func (p *ProjectView) renderTableHeader() string {
	var sb strings.Builder
	sb.WriteString(pad(" Name", wName))
	sb.WriteString(" ")
	sb.WriteString(pad("Kosten geschätzt", wKosten))
	sb.WriteString(" ")
	sb.WriteString(pad("Kosten tatsächlich", wKosten))
	sb.WriteString(" ")
	sb.WriteString(pad("Link", p.width-wName-wKosten-wKosten-3))
	return tableHeaderStyle.Render(sb.String())
}

func (p *ProjectView) renderSumRow(estimated, actual float64) string {
	var sb strings.Builder
	sb.WriteString(strings.Repeat(" ", wName-4))
	sb.WriteString("Summe:")
	sb.WriteString(money(estimated, wKosten))
	sb.WriteString(" ")
	sb.WriteString(money(actual, wKosten))
	return tableSumStyle.Render(sb.String())
}

func (p *ProjectView) renderTotalSum() string {
	totalEstimated := 0.0
	totalActual := 0.0
	for _, product := range p.project.Products {
		estimatedCost := product.EstimatedCost
		actualCost := product.ActualCost
		if product.Count != nil && *product.Count > 1 {
			estimatedCost *= float64(*product.Count)
			actualCost *= float64(*product.Count)
		}
		totalEstimated += estimatedCost
		totalActual += actualCost
	}
	var sb strings.Builder
	sb.WriteString("\n\n")
	sb.WriteString(strings.Repeat(" ", wName-11))
	sb.WriteString("Gesamtsumme:")
	sb.WriteString(money(totalEstimated, wKosten))
	sb.WriteString(" ")
	sb.WriteString(money(totalActual, wKosten))
	return totalSumStyle.Render(sb.String())
}

func (p *ProjectView) getProductStartIndex(category string) int {
	index := 0
	for _, product := range p.project.Products {
		if product.Category == category {
			return index
		}
		index++
	}
	return index
}

func (p *ProjectView) GetShortcuts() string {
	return "[↑][↓][←][→]Scroll [Space]Erledigt [e]Edit [n]Neu [q]Quit"
}

func (p *ProjectView) scrollViewport() {
	targetLine := p.getCursorLineNumber()
	if targetLine == 4 {
		p.viewport.YOffset = 0
	} else if targetLine < p.viewport.YOffset+2 {
		if targetLine > 2 {
			p.viewport.YOffset = targetLine - 1
		} else {
			p.viewport.YOffset = 0
		}
	} else if targetLine >= p.viewport.YOffset+p.viewport.Height {
		p.viewport.YOffset = targetLine - p.viewport.Height + 1
	}
}

func (p *ProjectView) getCursorLineNumber() int {
	line := 2
	currentCategory := ""

	for i, product := range p.project.Products {
		if product.Category != currentCategory {
			if currentCategory != "" {
				line++
			}
			line += 2
			currentCategory = product.Category
		}
		if i == p.cursorIndex {
			return line
		}
		line++
	}
	return 0
}

func (p *ProjectView) SetProject(project *model.Project) {
	p.project = project
}

func (p *ProjectView) GetProject() *model.Project {
	return p.project
}

func (p *ProjectView) toggleProductCompleted(index int) {
	if index < 0 || index >= len(p.project.Products) {
		return
	}

	newProducts := make([]model.Product, len(p.project.Products))
	for i, product := range p.project.Products {
		newProducts[i] = product
	}

	newProducts[index].Completed = !newProducts[index].Completed
	p.project.Products = newProducts
}
