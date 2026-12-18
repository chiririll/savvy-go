# Reports

## Report periods

The **Month**, **Quarter**, and **Year** dropdowns list only periods with at least one dated, confirmed transaction in the current space, newest first. When the selected period is unavailable, the report uses the newest available period of that type. If the space has no confirmed transactions with dates, the dropdowns are disabled. Account, category, and tag filters change the report results, not the available periods.

## Report colors

Category breakdowns, top transactions, and transaction dynamics use saved category colors when available and a neutral color otherwise. Transaction dynamics uses green for the income total and red for the expense total. The API returns `"color": null` instead of a default hex value when a category has no saved color or a dynamics series represents the total. Clients choose how to display those values.

## Money flow

In the Money Flow diagram on **Reports → Overview**, accounts that use the same currency share a color. The chart uses the same currency palette as the **Currencies** page, across spaces and report filters. Transfers between currencies blend the colors of the source and destination accounts, while all amounts are still shown in the space’s base currency. Categories use their configured colors when available.

## Spending activity

The spending activity calendar on **Reports → Overview** shows the past year through today, starting on a Sunday so the first week is full. If the selected dates extend outside that window, the calendar expands to include them. When you choose the **Year** filter, the calendar shows January through December for that year and stops on December 31. If the selected period ends in the future, its remaining days are filled with the same gray squares as days with no expenses. No extra squares are added past the selected end date.

Each square is a day. Months are labeled across the top, with Monday, Wednesday, and Friday on the left. Gray squares are days with no expenses. Account, category, and tag filters still apply, and other charts keep the selected date range.

The middle of the color scale is the median daily total on days with spending. The hottest color starts at the 95th percentile, so an unusually large expense doesn't wash out the rest of the calendar. Hover over a square to see its date, spending total, and expense transaction count. On narrow screens, scroll horizontally to see more weeks. The scroll area ends at the last week.
