# AGENT.md --- Telegram Ads Manager

## 1. Project overview

Telegram Ads Manager is a local Linux desktop application for managing
advertisements placed in Telegram channels. It is written in Go and uses
the Fyne GUI toolkit with a local SQLite database.

The project is being developed incrementally. Preserve working
functionality, make small changes, and run the test/build commands after
each change.

### Main goals

-   Manage advertisements and their lifecycle.
-   Track customer payments and allocate receipts across advertisements.
-   Show payment balances and dashboard statistics.
-   Back up and restore the local database.
-   Export application data to CSV.
-   Support Jalali and Gregorian date selection while retaining the
    existing Jalali date storage convention.
-   Keep the interface simple, consistent, and dark-themed.

## 2. Technology and environment

Known development environment:

-   OS: Ubuntu 26.04.1 LTS.
-   Go: 1.26.8 (`linux/amd64`).
-   Fyne: `fyne.io/fyne/v2` v2.8.2.
-   Database: SQLite using `modernc.org/sqlite`.
-   Jalali conversion: `github.com/jalaali/go-jalaali`.
-   Go module: `telegram-ads-manager`.
-   Main project directory used by the developer:
    `~/projects/telegram-ads-manager`.
-   Database filename: `telegram_ads.db`.

The application currently uses Fyne's dark theme and opens a window
around 1100 × 700.

Do not assume the environment or dependency versions have changed
without checking `go.mod`, `go version`, and the current source.

## 3. Current project structure

The known structure is:

``` text
telegram-ads-manager/
├── main.go
├── go.mod
├── go.sum
├── telegram_ads.db
└── internal/
    ├── models/
    │   ├── advertisement.go
    │   ├── payment.go
    │   ├── allocation.go
    │   └── dashboard.go
    ├── database/
    │   ├── database.go
    │   ├── advertisements.go
    │   ├── payments.go
    │   ├── allocations.go
    │   ├── dashboard.go
    │   ├── backup.go
    │   └── export.go
    ├── dates/
    │   ├── date.go
    │   └── date_test.go
    └── ui/
        ├── app.go
        ├── navigation.go
        ├── dashboard.go
        ├── advertisements.go
        ├── payments.go
        ├── allocations.go
        ├── settings.go
        ├── date_picker.go
        ├── theme.go
        └── components.go
```

This is the last known structure. Check the actual repository before
creating, renaming, or deleting files.

## 4. Domain rules and data model

### Advertisements

An advertisement has:

-   ID
-   Advertisement date
-   Advertisement hour (whole hour only, 00--23; no minutes)
-   Customer/orderer name
-   Removal date
-   Price in Toman
-   Finished status

The advertisement's payment status is derived from its allocated
payments. There is no `is_paid` field in the current intended
model/schema.

The `Advertisement` model has been:

``` go
type Advertisement struct {
    ID          int64
    Date        string
    Hour        string
    Customer    string
    RemovalDate string
    Price       int
    IsFinished  bool
}
```

### Payments

A payment/receipt has:

-   ID
-   Amount in Toman
-   Payment date
-   Description
-   Receipt file path

A single receipt may cover multiple advertisements. An advertisement may
also receive multiple partial payments. These relationships are
represented by `payment_allocations`.

### Payment allocations

An allocation links one payment to one advertisement and records the
amount allocated.

Important rules:

-   Total allocations against a payment must not exceed the payment
    amount.
-   Total allocations against an advertisement must not exceed its
    price.
-   A payment cannot be reduced below its already allocated total.
-   An advertisement price cannot be reduced below its already allocated
    total.
-   A payment with allocations cannot be deleted until its allocations
    are removed.
-   Editing or deleting an allocation must correctly restore/update the
    remaining balances.
-   Payment status is derived from allocated amount versus advertisement
    price (unpaid, partially paid, paid).

### Currency

All amounts are in Toman. Keep labels and validation messages consistent
with this.

## 5. Database

The database is local SQLite, currently named `telegram_ads.db`.

`database.OpenDatabase()` opens the database, enables foreign keys with:

``` sql
PRAGMA foreign_keys = ON;
```

and creates/ensures the required tables.

Known tables:

-   `advertisements`
-   `payments`
-   `payment_allocations`

The advertisements table has included fields equivalent to:

-   `id`
-   `ad_date`
-   `ad_time`
-   `customer_name`
-   `removal_date`
-   `price`
-   `is_finished`

The `ad_time` field is an integer constrained to 0--23. The payment
allocations table has foreign keys to payments and advertisements.

### Critical date-storage constraint

The existing UI and stored records use Jalali strings such as
`1405/09/03`. The current date picker also writes selected dates in
Jalali `YYYY/MM/DD` format.

**Do not silently migrate existing date values to Gregorian format.**
Existing records must remain readable. If a future change proposes
changing database storage to Gregorian ISO (`YYYY-MM-DD`), first:

1.  Inspect actual existing values and determine whether all are Jalali
    or whether mixed formats exist.
2.  Explain the migration and its consequences.
3.  Create and verify a database backup.
4.  Implement a safe, repeatable migration with validation and
    rollback/error handling.
5.  Test sorting, filtering, display, backup, restore, and CSV export
    with old and new records.

Until such a migration is deliberately approved and safely implemented,
preserve the current Jalali storage format.

## 6. Features already implemented

The following functionality was implemented and reported working by the
developer. Verify the current code before modifying it.

### Application shell and navigation

-   Fyne desktop application.
-   Dark theme.
-   Main window around 1100 × 700.
-   Navigation between Dashboard, Advertisements, Payments, Allocations,
    and Settings.
-   Shared application state in `internal/ui/app.go`.
-   Page content is swapped through the app's page container.

### Advertisement management

-   Add, list, edit, and delete advertisements.
-   Hour validation (0--23).
-   Price validation.
-   Customer and date validation.
-   Finished checkbox.
-   Search/filter by customer.
-   Completion filter: All, Active, Completed.
-   Payment filter: All, Unpaid, Partially paid, Paid.
-   Table shows date, hour, customer, removal date, price, payment
    status, and finished state.
-   Advertisement price cannot be reduced below allocated payments.

### Payment management

-   Add, list, edit, and delete payments.
-   Search by date/description.
-   Remaining balance is shown.
-   Payment amount cannot be reduced below allocated amount.
-   A payment with allocations cannot be deleted until those allocations
    are removed.

### Payment allocations

-   Select a payment and advertisement.
-   Allocate an amount.
-   Show allocation history.
-   Edit allocation amounts.
-   Delete allocations.
-   Validate positive amounts and available balances.
-   Refresh payment and advertisement balances/status after changes.
-   Support multiple allocations per receipt and multiple receipts per
    advertisement.

### Dashboard

The dashboard displays statistics including:

-   Total advertisements.
-   Active advertisements.
-   Completed advertisements.
-   Total advertisement value.
-   Allocated payments.
-   Outstanding balance.

### Backup and restore

-   Create SQLite backups using `VACUUM INTO`.
-   Refuse to overwrite an existing backup.
-   Refuse source/destination path collisions.
-   Restore validates database integrity and expected schema.
-   Restore replaces application data transactionally and refreshes
    in-memory UI state.
-   Developer reported backup and restore tested successfully.

Always preserve the existing safety checks when changing backup/restore
code.

### CSV export

Exports are implemented for:

-   Advertisements.
-   Payments.
-   Allocations.

The exporter refuses overwrites and protects against spreadsheet formula
injection. Developer reported all exports tested successfully.

### Settings

Settings page includes backup, restore, and CSV export controls. It was
made scrollable to avoid the window resizing/overflow issue.

## 7. Date conversion and date picker

### Conversion package

`internal/dates/date.go` provides Jalali/Gregorian conversion helpers.

The third-party module import must use the module path with a package
alias:

``` go
jalaali "github.com/jalaali/go-jalaali"
```

Do not use `"jalaali"` as the import path.

The package provides functions equivalent to:

-   `JalaliToGregorian("YYYY/MM/DD")` → `"YYYY-MM-DD"`
-   `GregorianToJalali("YYYY-MM-DD")` → `"YYYY/MM/DD"`

`internal/dates/date_test.go` tests conversion and invalid dates. The
tests passed after fixing the import path.

### Reusable Fyne date picker

`internal/ui/date_picker.go` contains reusable date picker UI, currently
used for advertisement date and removal date fields.

Current known behavior:

-   A `Choose date` button opens a custom date picker dialog.
-   The user can switch between Jalali and Gregorian calendar views.
-   Jalali calendar has previous/next month navigation.
-   Selecting a date writes it into the linked entry in Jalali
    `YYYY/MM/DD` format.
-   A `Today` button fills the current local date, converted to Jalali.
-   The dialog shows the selected date.
-   The same reusable field is used for advertisement date and removal
    date.
-   The developer tested creating and editing advertisements with the
    date picker successfully.
-   The Today button and selected-date label were also reported working.

### Date entry appearance / editing

Fyne `widget.Entry.Disable()` makes text appear disabled/muted. The
current date picker intentionally keeps the entry visually enabled so
the selected date appears as normal text.

The current implementation prevents manual editing by restoring the last
selected value through `OnChanged`. Preserve this behavior unless a
better supported read-only approach is verified for the installed Fyne
version.

When updating the date picker, test both add and edit forms. Avoid
changing the date field value when the user merely opens or closes the
picker.

## 8. Immediate next task

**Status: payment date picker added to the add-payment form.** The
reusable `datePickerField` now wraps the payment date entry in
`internal/ui/payments.go`.

Important correction to section 6: the current `PaymentsPage` has
**no edit or delete UI**. It only builds the add-payment form and the
payment history table; `database.UpdatePayment` and
`database.DeletePayment` exist but are not called from the UI. A future
task could add row selection plus edit/delete dialogs, reusing the same
date picker.

Also note the date field clearing fix in `internal/ui/date_picker.go`:
programmatic `SetText("")` now clears the field, while manual typing is
still reverted.

### Original task (add form)

Before editing, inspect the current `internal/ui/payments.go` and
identify:

-   The payment date entry used when adding a payment.
-   The payment date entry used when editing a payment.
-   How the form is assembled and how the payment date is saved.

Then use the already implemented reusable helper, likely:

``` go
datePickerField(a.Window, paymentDateEntry)
```

Use the actual variable names from the current source; do not assume
they match the example.

Requirements:

-   Payment date must support Jalali and Gregorian calendar selection.
-   Today button must work.
-   Selected date must display as normal text.
-   The selected date must be shown in the picker dialog.
-   The saved date must remain in Jalali `YYYY/MM/DD` format for
    compatibility with existing data.
-   Both add and edit payment forms must use the picker.
-   Do not disturb payment allocation, balance calculations, receipt
    paths, search, or delete restrictions.

After changes, run:

``` bash
gofmt -w internal/ui/payments.go
go test ./...
go run .
```

Test adding and editing payments and verify the payment date is saved
and displayed correctly.

## 9. Remaining roadmap

These are possible next tasks, not claims that they are already
implemented. Confirm priorities with the developer before undertaking
large changes.

### Near-term

1.  Finish adding date picker to payment add/edit forms.
2.  Test all date picker use cases:
    -   Advertisement date.
    -   Removal date.
    -   Payment date.
    -   Today button.
    -   Jalali/Gregorian switching.
    -   Previous/next Jalali month navigation.
    -   Existing date preselection during edit.
    -   Correct normal text color.
3.  Review date validation and sorting/filtering behavior with Jalali
    strings. Lexicographical sorting is only reliable for consistently
    zero-padded `YYYY/MM/DD` values; confirm all existing data follows
    this format.
4.  Add automated tests for database and business rules where practical.

### Potential quality improvements

-   Improve error handling and user feedback for database and file
    operations.
-   Add confirmation dialogs for destructive actions if any are missing.
-   Review empty states and validation messages.
-   Review keyboard navigation and accessibility.
-   Add tests for payment allocation edge cases and backup/restore.
-   Verify CSV exports with Persian/Jalali text and Toman values.
-   Review database connection shutdown/cleanup.
-   Review app startup behavior when the database file is missing or
    corrupt.
-   Consider a configurable database/backup location.
-   Consider packaging and distribution for Ubuntu/Linux after the core
    functionality is stable.

### Data migration (only if deliberately chosen)

Consider storing dates internally in Gregorian ISO format to make
chronological sorting and filtering simpler, while displaying Jalali
dates in the UI. This is not currently implemented and must not be
introduced without inspecting and backing up existing data and writing a
safe migration.

### Packaging and distribution

Potential future work:

-   Build a Linux release binary.
-   Investigate Fyne packaging options for Ubuntu.
-   Provide a simple installation and update process.
-   Document backup location and recovery procedure.

## 10. Development workflow and instructions for an AI coding agent

Follow these rules when working on this repository:

1.  **Inspect before changing.** Read the relevant source files and
    understand existing patterns before proposing edits.
2.  **Do not invent code structure.** Use the actual current files,
    identifiers, function signatures, and imports.
3.  **Make small changes.** Prefer one focused feature or a small number
    of files per step.
4.  **Preserve working features.** In particular, do not break
    allocations, balance calculations, backups, restores, exports, or
    existing date records.
5.  **Explain file locations.** Always specify exact file paths and what
    code to add, replace, or remove.
6.  **Avoid unnecessary rewrites.** Do not replace whole files when a
    focused change is sufficient.
7.  **Respect Go conventions.** Run `gofmt` on changed Go files.
8.  **Test after each step.** Run `go test ./...`; for UI changes, also
    run `go run .` and describe manual test cases.
9.  **Do not claim tests passed unless their output confirms it.**
10. **Protect user data.** Never delete, reset, or migrate
    `telegram_ads.db` casually. Recommend and verify a backup before
    risky database changes.
11. **Keep the UI consistent.** The application uses Fyne and a dark
    theme. Reuse existing widgets/helpers where possible.
12. **Keep explanations beginner-friendly.** The developer is
    experienced in PHP/Laravel but is still learning Go. Explain
    Go-specific patterns when they matter.
13. **Keep responses manageable.** Prefer two or three files at a time,
    with exact commands and clear verification steps.
14. **Ask for source code when needed.** If the exact current file
    contents are not available, ask the developer to paste the relevant
    file rather than guessing.
15. **Do not add dependencies casually.** Explain why a dependency is
    needed and prefer existing project dependencies when possible.

## 11. Useful commands

Run from the project root:

``` bash
# Check Go version
go version

# Format Go source
gofmt -w internal/

# Run all tests
go test ./...

# Run the desktop application
go run .

# Inspect module dependencies
go mod tidy

# Build the application
go build -o telegram-ads-manager .
```

Before committing changes, check:

``` bash
git status
git diff
go test ./...
```

## 12. Current status summary

At the last confirmed point:

-   Core advertisement, payment, allocation, dashboard, backup/restore,
    CSV export, and settings functionality was reported working.
-   Jalali/Gregorian conversion tests passed.
-   The reusable date picker compiled and was connected to advertisement
    creation and editing.
-   The date picker includes Today, calendar mode switching, Jalali
    month navigation, selected-date display, and normal text appearance.
-   The date picker is connected to advertisement creation/editing and
    the payment add form. Payment edit/delete UI does not exist yet.
-   The interface was visually refreshed: a custom dark theme
    (`internal/ui/theme.go`), reusable cards/stat tiles/sidebar items
    (`internal/ui/components.go`), a sidebar with active-page accent
    bar, dashboard stat cards with a collection-progress bar, and
    card-wrapped forms on every page. Functionality was preserved.
-   The developer most recently asked for a more beautiful UI.
