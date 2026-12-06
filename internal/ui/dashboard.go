package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"telegram-ads-manager/internal/database"
)

// DashboardPage creates the dashboard screen.
func (a *App) DashboardPage() fyne.CanvasObject {
	stats, err := database.GetDashboardStats(a.DB)
	if err != nil {
		return container.NewVBox(
			pageHeading("Dashboard", "An overview of your advertising business."),
			card(container.NewVBox(
				sectionTitle("Could not load statistics"),
				mutedLabel(err.Error()),
			)),
		)
	}

	accentBlue := colorPrimary
	accentTeal := colorAccentTeal
	accentPurple := colorAccentPurple
	accentSuccess := colorSuccess
	accentDanger := colorDanger

	overviewCards := container.NewGridWrap(
		fyne.NewSize(258, 114),
		statTile(
			"Total advertisements",
			fmt.Sprintf("%d", stats.TotalAdvertisements),
			accentBlue,
		),
		statTile(
			"Active advertisements",
			fmt.Sprintf("%d", stats.ActiveAdvertisements),
			accentTeal,
		),
		statTile(
			"Completed advertisements",
			fmt.Sprintf("%d", stats.CompletedAdvertisements),
			accentPurple,
		),
	)

	moneyCards := container.NewGridWrap(
		fyne.NewSize(258, 114),
		statTile(
			"Total advertisement value",
			fmt.Sprintf("%d Toman", stats.TotalAdValue),
			accentBlue,
		),
		statTile(
			"Received payments",
			fmt.Sprintf("%d Toman", stats.AllocatedPayments),
			accentSuccess,
		),
		statTile(
			"Outstanding balance",
			fmt.Sprintf("%d Toman", stats.OutstandingBalance),
			accentDanger,
		),
	)

	// Outstanding balance health hint.
	var healthNote fyne.CanvasObject

	switch {
	case stats.TotalAdValue == 0:
		healthNote = mutedLabel(
			"Add advertisements and payments to start tracking your balance.",
		)
	case stats.OutstandingBalance <= 0:
		healthNote = card(container.NewVBox(
			sectionTitle("All advertisements are fully paid"),
			mutedLabel("Received payments cover the total advertisement value."),
		))
	default:
		fraction := float64(stats.AllocatedPayments) /
			float64(stats.TotalAdValue)
		if fraction < 0 {
			fraction = 0
		} else if fraction > 1 {
			fraction = 1
		}

		progress := widget.NewProgressBar()
		progress.Min = 0
		progress.Max = 1
		progress.Value = fraction

		healthNote = card(container.NewVBox(
			sectionTitle("Collection progress"),
			mutedLabel(fmt.Sprintf(
				"%d of %d Toman received (%.1f%%).",
				stats.AllocatedPayments,
				stats.TotalAdValue,
				fraction*100,
			)),
			progress,
		))
	}

	return container.NewScroll(container.NewVBox(
		pageHeading(
			"Dashboard",
			"An overview of your advertising business.",
		),
		overviewCards,
		moneyCards,
		healthNote,
	))
}
