package ui

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"telegram-ads-manager/internal/database"
	"telegram-ads-manager/internal/models"
)

// PaymentsPage creates the payment management screen.
func (a *App) PaymentsPage() fyne.CanvasObject {
	paymentDateEntry := widget.NewEntry()
	paymentDateEntry.SetPlaceHolder("Example: 1405/09/03")

	paymentAmountEntry := widget.NewEntry()
	paymentAmountEntry.SetPlaceHolder("Amount in Toman")

	paymentDescriptionEntry := widget.NewEntry()
	paymentDescriptionEntry.SetPlaceHolder("Optional description")

	receiptPathEntry := widget.NewEntry()
	receiptPathEntry.SetPlaceHolder("Optional receipt file path")

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Search by date or description...")

	filteredIndices := []int{}

	paymentList := widget.NewTable(
		func() (int, int) {
			return len(filteredIndices) + 1, 5
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Payment")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)

			if id.Row == 0 {
				headers := []string{
					"Date",
					"Amount (Toman)",
					"Remaining (Toman)",
					"Description",
					"Receipt",
				}

				label.SetText(headers[id.Col])
				label.TextStyle = fyne.TextStyle{Bold: true}
				return
			}

			payment := a.Payments[filteredIndices[id.Row-1]]

			remaining, err := database.GetPaymentRemaining(a.DB, payment.ID)
			if err != nil {
				label.SetText("Error")
				return
			}

			values := []string{
				payment.PaymentDate,
				fmt.Sprintf("%d", payment.Amount),
				fmt.Sprintf("%d", remaining),
				payment.Description,
				payment.ReceiptPath,
			}

			label.SetText(values[id.Col])
			label.TextStyle = fyne.TextStyle{}
		},
	)

	paymentList.SetColumnWidth(0, 110)
	paymentList.SetColumnWidth(1, 140)
	paymentList.SetColumnWidth(2, 150)
	paymentList.SetColumnWidth(3, 200)
	paymentList.SetColumnWidth(4, 200)

	refreshPaymentList := func() {
		filteredIndices = filteredIndices[:0]

		searchText := strings.ToLower(strings.TrimSpace(searchEntry.Text))

		for i, payment := range a.Payments {
			searchableText := strings.ToLower(
				payment.PaymentDate + " " + payment.Description,
			)

			if searchText != "" &&
				!strings.Contains(searchableText, searchText) {
				continue
			}

			filteredIndices = append(filteredIndices, i)
		}

		paymentList.Refresh()
	}

	searchEntry.OnChanged = func(_ string) {
		refreshPaymentList()
	}

	refreshPaymentList()

	addPaymentButton := widget.NewButton("Register Payment", func() {
		amount, err := strconv.Atoi(paymentAmountEntry.Text)
		if err != nil || amount <= 0 {
			dialog.ShowInformation(
				"Invalid Amount",
				"Please enter a valid payment amount greater than zero.",
				a.Window,
			)
			return
		}

		if paymentDateEntry.Text == "" {
			dialog.ShowInformation(
				"Missing Date",
				"Please enter the payment date.",
				a.Window,
			)
			return
		}

		payment := models.Payment{
			Amount:      amount,
			PaymentDate: paymentDateEntry.Text,
			Description: paymentDescriptionEntry.Text,
			ReceiptPath: receiptPathEntry.Text,
		}

		if err := database.SavePayment(a.DB, &payment); err != nil {
			dialog.ShowError(err, a.Window)
			return
		}

		a.Payments = append(a.Payments, payment)
		refreshPaymentList()

		paymentDateEntry.SetText("")
		paymentAmountEntry.SetText("")
		paymentDescriptionEntry.SetText("")
		receiptPathEntry.SetText("")

		dialog.ShowInformation(
			"Payment Saved",
			"Payment was successfully registered.",
			a.Window,
		)
	})

	paymentForm := sectionCard(
		"Register New Payment",
		"Record a customer receipt. It can later be allocated to advertisements.",
		container.NewVBox(
			widget.NewForm(
				widget.NewFormItem("Payment date", datePickerField(a.Window, paymentDateEntry)),
				widget.NewFormItem("Amount (Toman)", paymentAmountEntry),
				widget.NewFormItem("Description", paymentDescriptionEntry),
				widget.NewFormItem("Receipt path", receiptPathEntry),
			),
			primaryButton(
				"Register Payment",
				theme.ContentAddIcon(),
				func() { addPaymentButton.OnTapped() },
			),
		),
	)

	return container.NewScroll(container.NewVBox(
		pageHeading(
			"Payments",
			"Track customer receipts and their remaining balances.",
		),
		paymentForm,
		sectionCard(
			"Payment History",
			"Search receipts by date or description.",
			container.NewVBox(
				searchEntry,
				scrollList(paymentList),
			),
		),
	))
}
