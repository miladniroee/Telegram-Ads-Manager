package ui

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"telegram-ads-manager/internal/database"
)

// AllocationsPage creates the payment allocation screen.
func (a *App) AllocationsPage() fyne.CanvasObject {
	var selectedAllocationID int64
	var selectedAllocationAmount int

	a.PaymentSelect = widget.NewSelect(
		[]string{},
		func(value string) {
			a.SelectedPaymentID = a.PaymentOptions[value]
			a.updateAllocationStatus()
		},
	)

	a.AdvertisementSelect = widget.NewSelect(
		[]string{},
		func(value string) {
			a.SelectedAdvertisementID = a.AdvertisementOptions[value]
			a.updateAllocationStatus()
		},
	)

	allocationAmountEntry := widget.NewEntry()
	allocationAmountEntry.SetPlaceHolder("Amount in Toman")

	a.AllocationStatus = widget.NewLabel(
		"Select a payment and an advertisement.",
	)

	a.AllocationHistory = widget.NewTable(
		func() (int, int) {
			allocations, err := database.GetPaymentAllocations(a.DB)
			if err != nil {
				return 0, 5
			}
			return len(allocations) + 1, 5
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Allocation")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)

			if id.Row == 0 {
				headers := []string{
					"Payment ID",
					"Ad ID",
					"Customer",
					"Amount (Toman)",
					"Payment Date",
				}
				label.SetText(headers[id.Col])
				label.TextStyle = fyne.TextStyle{Bold: true}
				return
			}

			allocations, err := database.GetPaymentAllocations(a.DB)
			if err != nil || id.Row-1 >= len(allocations) {
				label.SetText("")
				return
			}

			allocation := allocations[id.Row-1]

			values := []string{
				fmt.Sprintf("%d", allocation.PaymentID),
				fmt.Sprintf("%d", allocation.AdvertisementID),
				allocation.CustomerName,
				fmt.Sprintf("%d", allocation.Amount),
				allocation.PaymentDate,
			}

			label.SetText(values[id.Col])
			label.TextStyle = fyne.TextStyle{}
		},
	)

	a.AllocationHistory.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 {
			return
		}

		allocations, err := database.GetPaymentAllocations(a.DB)
		if err != nil {
			dialog.ShowError(err, a.Window)
			return
		}

		index := id.Row - 1
		if index < 0 || index >= len(allocations) {
			return
		}

		selectedAllocationID = allocations[index].ID
		selectedAllocationAmount = allocations[index].Amount
	}

	editAllocationButton := widget.NewButton(
		"Edit Allocation",
		func() {
			if selectedAllocationID == 0 {
				dialog.ShowInformation(
					"No Allocation Selected",
					"Please select an allocation from the history table.",
					a.Window,
				)
				return
			}

			amountEntry := widget.NewEntry()
			amountEntry.SetText(strconv.Itoa(selectedAllocationAmount))

			form := dialog.NewForm(
				"Edit Allocation",
				"Save",
				"Cancel",
				[]*widget.FormItem{
					widget.NewFormItem("Amount (Toman)", amountEntry),
				},
				func(confirmed bool) {
					if !confirmed {
						return
					}

					newAmount, err := strconv.Atoi(amountEntry.Text)
					if err != nil || newAmount <= 0 {
						dialog.ShowInformation(
							"Invalid Amount",
							"Enter a valid amount greater than zero.",
							a.Window,
						)
						return
					}

					err = database.UpdateAllocationAmount(
						a.DB,
						selectedAllocationID,
						newAmount,
					)
					if err != nil {
						dialog.ShowError(err, a.Window)
						return
					}

					selectedAllocationID = 0
					selectedAllocationAmount = 0

					a.AllocationHistory.UnselectAll()
					a.AllocationHistory.Refresh()
					a.updateAllocationStatus()

					if a.AdvertisementList != nil {
						a.AdvertisementList.Refresh()
					}

					dialog.ShowInformation(
						"Allocation Updated",
						"Allocation was successfully updated.",
						a.Window,
					)
				},
				a.Window,
			)

			form.Show()
		},
	)

	deleteAllocationButton := widget.NewButton(
		"Delete Allocation",
		func() {
			if selectedAllocationID == 0 {
				dialog.ShowInformation(
					"No Allocation Selected",
					"Please select an allocation from the history table.",
					a.Window,
				)
				return
			}

			dialog.ShowConfirm(
				"Delete Allocation",
				"Are you sure you want to delete this allocation?",
				func(confirmed bool) {
					if !confirmed {
						return
					}

					err := database.DeleteAllocation(
						a.DB,
						selectedAllocationID,
					)
					if err != nil {
						dialog.ShowError(err, a.Window)
						return
					}

					selectedAllocationID = 0
					selectedAllocationAmount = 0

					a.AllocationHistory.UnselectAll()
					a.AllocationHistory.Refresh()
					a.updateAllocationStatus()

					if a.AdvertisementList != nil {
						a.AdvertisementList.Refresh()
					}

					dialog.ShowInformation(
						"Allocation Deleted",
						"Allocation was successfully deleted.",
						a.Window,
					)
				},
				a.Window,
			)
		},
	)

	addAllocationButton := widget.NewButton(
		"Allocate Payment",
		func() {
			if a.SelectedPaymentID == 0 ||
				a.SelectedAdvertisementID == 0 {
				dialog.ShowInformation(
					"Missing Selection",
					"Please select both a payment and an advertisement.",
					a.Window,
				)
				return
			}

			amount, err := strconv.Atoi(allocationAmountEntry.Text)
			if err != nil || amount <= 0 {
				dialog.ShowInformation(
					"Invalid Amount",
					"Enter a valid amount greater than zero.",
					a.Window,
				)
				return
			}

			err = database.AllocatePayment(
				a.DB,
				a.SelectedPaymentID,
				a.SelectedAdvertisementID,
				amount,
			)
			if err != nil {
				dialog.ShowError(err, a.Window)
				a.updateAllocationStatus()
				return
			}

			a.AllocationHistory.Refresh()
			allocationAmountEntry.SetText("")
			a.updateAllocationStatus()

			// Refresh the advertisement table to show the new payment status.
			if a.AdvertisementList != nil {
				a.AdvertisementList.Refresh()
			}

			dialog.ShowInformation(
				"Allocation Saved",
				"Payment was successfully allocated.",
				a.Window,
			)
		},
	)

	// Load the available payments and advertisements.
	a.RefreshAllocationOptions()

	return container.NewScroll(container.NewVBox(
		pageHeading(
			"Payment Allocations",
			"Apply customer receipts to advertisements and track balances.",
		),
		sectionCard(
			"Allocate a Payment to an Advertisement",
			"Select a receipt, choose an advertisement, then enter the amount.",
			container.NewVBox(
				fieldRow("Payment", a.PaymentSelect),
				fieldRow("Advertisement", a.AdvertisementSelect),
				fieldRow("Amount (Toman)", allocationAmountEntry),
				a.AllocationStatus,
				primaryButton(
					"Allocate Payment",
					theme.ContentAddIcon(),
					func() { addAllocationButton.OnTapped() },
				),
			),
		),
		sectionCard(
			"Allocation History",
			"Edit or remove existing allocations.",
			container.NewVBox(
				toolbar(
					editAllocationButton,
					deleteAllocationButton,
				),
				scrollList(a.AllocationHistory),
			),
		),
	))
}

// RefreshAllocationOptions refreshes the available payments and advertisements.
func (a *App) RefreshAllocationOptions() {
	if a.PaymentSelect == nil || a.AdvertisementSelect == nil {
		return
	}

	a.PaymentOptions = make(map[string]int64)
	a.AdvertisementOptions = make(map[string]int64)

	paymentLabels := []string{}

	for _, payment := range a.Payments {
		label := fmt.Sprintf(
			"Payment #%d — %d Toman (%s)",
			payment.ID,
			payment.Amount,
			payment.PaymentDate,
		)

		a.PaymentOptions[label] = payment.ID
		paymentLabels = append(paymentLabels, label)
	}

	advertisementLabels := []string{}

	for _, ad := range a.Advertisements {
		label := fmt.Sprintf(
			"Ad #%d — %s — %s",
			ad.ID,
			ad.Customer,
			ad.Date,
		)

		a.AdvertisementOptions[label] = ad.ID
		advertisementLabels = append(advertisementLabels, label)
	}

	a.PaymentSelect.SetOptions(paymentLabels)
	a.AdvertisementSelect.SetOptions(advertisementLabels)

	a.SelectedPaymentID = 0
	a.SelectedAdvertisementID = 0

	a.PaymentSelect.ClearSelected()
	a.AdvertisementSelect.ClearSelected()

	a.updateAllocationStatus()

	if a.AllocationHistory != nil {
		a.AllocationHistory.Refresh()
	}
}

// updateAllocationStatus displays the remaining payment and advertisement balances.
func (a *App) updateAllocationStatus() {
	if a.AllocationStatus == nil {
		return
	}

	if a.SelectedPaymentID == 0 || a.SelectedAdvertisementID == 0 {
		a.AllocationStatus.SetText(
			"Select a payment and an advertisement.",
		)
		return
	}

	paymentRemaining, err := database.GetPaymentRemaining(
		a.DB,
		a.SelectedPaymentID,
	)
	if err != nil {
		a.AllocationStatus.SetText("Could not read payment balance.")
		return
	}

	adBalance, err := database.GetAdvertisementBalance(
		a.DB,
		a.SelectedAdvertisementID,
	)
	if err != nil {
		a.AllocationStatus.SetText("Could not read advertisement balance.")
		return
	}

	a.AllocationStatus.SetText(fmt.Sprintf(
		"Remaining payment: %d Toman\nOutstanding advertisement balance: %d Toman",
		paymentRemaining,
		adBalance,
	))
}
