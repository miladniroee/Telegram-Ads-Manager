package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// card wraps content in a rounded, bordered surface. The theme's card
// color is used, with a subtle stroke to separate it from the background.
func card(content fyne.CanvasObject) fyne.CanvasObject {
	background := canvas.NewRectangle(theme.Color(theme.ColorNameButton))
	background.CornerRadius = theme.Size(theme.SizeNameCardRadius)
	background.StrokeColor = theme.Color(theme.ColorNameSeparator)
	background.StrokeWidth = 1

	return container.NewStack(
		background,
		container.NewPadded(content),
	)
}

// sectionCard is a card with a title and an optional subtitle.
func sectionCard(
	title string,
	subtitle string,
	content fyne.CanvasObject,
) fyne.CanvasObject {
	items := []fyne.CanvasObject{
		sectionTitle(title),
	}

	if subtitle != "" {
		items = append(items, mutedLabel(subtitle))
	}

	items = append(items, container.NewVBox(content))

	return card(container.NewVBox(items...))
}

// statTile renders a dashboard metric with a colored accent bar.
func statTile(
	title string,
	value string,
	accent color.Color,
) fyne.CanvasObject {
	accentBar := canvas.NewRectangle(accent)
	accentBar.CornerRadius = 2
	accentBar.SetMinSize(fyne.NewSize(4, 0))

	titleLabel := mutedLabel(title)

	valueLabel := canvas.NewText(value, theme.Color(theme.ColorNameForeground))
	valueLabel.TextSize = theme.Size(theme.SizeNameHeadingText)
	valueLabel.TextStyle = fyne.TextStyle{Bold: true}

	textBlock := container.NewVBox(titleLabel, valueLabel)

	return card(container.NewBorder(
		nil,
		nil,
		accentBar,
		nil,
		container.NewHBox(textBlock),
	))
}

// pageHeading renders the large title and description at the top of a page.
func pageHeading(title string, subtitle string) fyne.CanvasObject {
	titleLabel := canvas.NewText(title, theme.Color(theme.ColorNameForeground))
	titleLabel.TextSize = theme.Size(theme.SizeNameHeadingText)
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	items := []fyne.CanvasObject{titleLabel}

	if subtitle != "" {
		subtitleLabel := canvas.NewText(
			subtitle,
			theme.Color(theme.ColorNamePlaceHolder),
		)
		subtitleLabel.TextSize = theme.Size(theme.SizeNameText)
		items = append(items, subtitleLabel)
	}

	return container.NewVBox(items...)
}

// sectionTitle is a bold label used inside cards.
func sectionTitle(text string) *widget.Label {
	return widget.NewLabelWithStyle(
		text,
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)
}

// mutedLabel is a secondary-text label.
func mutedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{}
	label.Importance = widget.LowImportance
	return label
}

// primaryButton creates an emphasized action button.
func primaryButton(
	label string,
	icon fyne.Resource,
	tapped func(),
) *widget.Button {
	button := widget.NewButtonWithIcon(label, icon, tapped)
	button.Importance = widget.HighImportance
	return button
}

// dangerButton creates a destructive action button.
func dangerButton(
	label string,
	icon fyne.Resource,
	tapped func(),
) *widget.Button {
	button := widget.NewButtonWithIcon(label, icon, tapped)
	button.Importance = widget.DangerImportance
	return button
}

// navItem makes a full-width, left-aligned button for the sidebar.
// The active page gets a colored accent bar on its leading edge so the
// selection stays clear even while another item is hovered.
func navItem(
	label string,
	icon fyne.Resource,
	selected bool,
	tapped func(),
) fyne.CanvasObject {
	button := widget.NewButtonWithIcon(label, icon, tapped)
	button.Alignment = widget.ButtonAlignLeading
	button.Importance = widget.LowImportance

	var accent fyne.CanvasObject = layout.NewSpacer()

	if selected {
		bar := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
		bar.CornerRadius = 2
		bar.SetMinSize(fyne.NewSize(3, 0))
		accent = bar
	}

	return container.NewBorder(
		nil,
		nil,
		accent,
		nil,
		button,
	)
}

// verticalSpacer returns an expanding spacer.
func verticalSpacer() fyne.CanvasObject {
	return layout.NewSpacer()
}

// toolbar wraps a row of action buttons consistently.
func toolbar(buttons ...fyne.CanvasObject) fyne.CanvasObject {
	return container.NewHBox(buttons...)
}

// scrollList wraps a table in a vertical scroll with a sensible minimum
// height so it does not collapse inside the page-level scroll.
func scrollList(content fyne.CanvasObject) *container.Scroll {
	scroll := container.NewVScroll(content)
	scroll.SetMinSize(fyne.NewSize(240, 340))
	return scroll
}

// fieldRow lays out a label above its input, like a modern form row.
func fieldRow(label string, field fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(
		mutedLabel(label),
		field,
	)
}
