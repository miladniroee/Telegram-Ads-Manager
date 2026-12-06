package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// pageDefinition describes a navigation entry and how to build its page.
type pageDefinition struct {
	title string
	icon  fyne.Resource
	build func() fyne.CanvasObject
}

// pages returns the navigation pages in display order.
func (a *App) pages() []pageDefinition {
	return []pageDefinition{
		{"Dashboard", theme.HomeIcon(), func() fyne.CanvasObject {
			return a.DashboardPage()
		}},
		{"Advertisements", theme.DocumentIcon(), func() fyne.CanvasObject {
			return a.AdvertisementsPage()
		}},
		{"Payments", theme.MailSendIcon(), func() fyne.CanvasObject {
			return a.PaymentsPage()
		}},
		{"Payment Allocations", theme.ContentCopyIcon(), func() fyne.CanvasObject {
			return a.AllocationsPage()
		}},
		{"Settings", theme.SettingsIcon(), func() fyne.CanvasObject {
			return a.SettingsPage()
		}},
	}
}

// ShowPage changes the content displayed in the main area and updates
// the sidebar highlight.
func (a *App) ShowPage(title string, content fyne.CanvasObject) {
	a.PageContent.Objects = []fyne.CanvasObject{content}
	a.PageContent.Refresh()
	a.SetActivePage(title)
}

// BuildNavigation creates the main application layout and sidebar.
func (a *App) BuildNavigation() {
	a.FyneApp.Settings().SetTheme(newAppTheme())

	mainArea := container.NewPadded(a.PageContent)

	a.Sidebar = container.NewStack(a.buildSidebar())

	layout := container.NewBorder(
		nil,
		nil,
		a.Sidebar,
		nil,
		mainArea,
	)

	a.Window.SetContent(layout)
}

// buildSidebar creates the fixed-width navigation column.
func (a *App) buildSidebar() fyne.CanvasObject {
	brand := canvas.NewText(
		"Telegram Ads",
		theme.Color(theme.ColorNameForeground),
	)
	brand.TextSize = 20
	brand.TextStyle = fyne.TextStyle{Bold: true}

	brandSub := canvas.NewText(
		"Advertising manager",
		theme.Color(theme.ColorNamePlaceHolder),
	)
	brandSub.TextSize = theme.Size(theme.SizeNameCaptionText)

	header := container.NewVBox(
		container.NewPadded(container.NewVBox(brand, brandSub)),
		canvas.NewRectangle(theme.Color(theme.ColorNameSeparator)),
	)

	navButtons := container.NewVBox()

	for _, page := range a.pages() {
		page := page

		button := navItem(
			page.title,
			page.icon,
			a.ActivePage == page.title,
			func() {
				a.ShowPage(page.title, page.build())
			},
		)

		navButtons.Add(button)
	}

	footer := container.NewVBox(
		mutedLabel("Stored locally in SQLite"),
	)

	sidebarBackground := canvas.NewRectangle(theme.Color(theme.ColorNameOverlayBackground))
	sidebarBackground.SetMinSize(fyne.NewSize(225, 0))

	return container.NewStack(
		sidebarBackground,
		container.NewBorder(
			header,
			container.NewPadded(footer),
			nil,
			canvas.NewRectangle(theme.Color(theme.ColorNameSeparator)),
			container.NewPadded(navButtons),
		),
	)
}

// SetActivePage rebuilds the sidebar so the current page is highlighted.
func (a *App) SetActivePage(title string) {
	a.ActivePage = title

	if sidebar := a.Sidebar; sidebar != nil {
		sidebar.Objects = []fyne.CanvasObject{a.buildSidebar()}
		sidebar.Refresh()
	}
}
