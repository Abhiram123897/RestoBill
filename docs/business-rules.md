# RestoBill Business Rules

This is the single source of truth for how the system behaves.
Change a rule here first, then change the code and tests.

## 1. Order lifecycle

```
open ──> served ──> billed ──> paid
  │         │          │
  └─────────┴──────────┴──> cancelled
```

| Status | Meaning |
|---|---|
| `open` | Order taken, items can change |
| `served` | Waiter marked the food as served (optional marker) |
| `billed` | Bill requested, pre-bill shown, not yet paid |
| `paid` | Settled. Final. |
| `cancelled` | Dropped. Final. |

- `paid` and `cancelled` are final. No edits.
- Adding or removing items on a `served` or `billed` order sets it back to `open`.
- Cancel is allowed from `open` and `served` by any staff. Cancel from `billed` is admin only and needs a reason.
- `billed` is set only by "Request bill". `paid` is set only by settlement. Neither can be set by a manual status change.
- A dine-in order needs a table. Takeaway and delivery have none.
- Delivery needs customer name, 10-digit phone and address.

## 2. Table status (derived, never stored)

A table's status is calculated from its orders:

| Status | When |
|---|---|
| `occupied` | It has an `open` or `served` order |
| `billing` | Its only unpaid order is `billed` |
| `reserved` | Reserved flag is set and no live order |
| `disabled` | Disabled flag is set |
| `available` | None of the above |

- Only `reserved` and `disabled` are stored, as flags (`PATCH /tables/:id/flags`).
- A disabled table refuses new orders. A table with a running order cannot be disabled, and a table in use cannot be reserved.
- Creating an order on a reserved table clears the reserved flag, because the reservation is fulfilled.
- One `open` or `served` order per table. A `billed` order does not block a new order, because the party may have left and be paying at the counter.
- Paying or cancelling the last live order makes the table `available` automatically.

## 3. The bill

There is no bill record until payment. Before that, the bill is a pre-bill calculated from the order:

1. Subtotal = sum of quantity x unit price (price is copied from the menu when the item is added).
2. Item and bill discounts reduce the amount (percent or fixed, never more than the amount).
3. Tax is charged per item by its tax category (Food 5%, Packaged 18%, Exempt 0%) on the discounted amount.
4. Service charge applies to dine-in only, can be waived per order, and is a setting.
5. CGST and SGST are each half of the tax.
6. Round-off brings the total to a whole rupee, and is shown as its own line.

A bill (invoice) is created at settlement with a sequential number `INV-YYYY-00001`. A bill never changes after it is created.

## 4. Payment

- Settlement is one request with a list of payments, for example cash 200 plus UPI 157.
- The payments must add up exactly to the total. All-or-nothing, in one transaction: payments, invoice, order `paid`.
- Methods: cash, card, UPI. Card and UPI need a reference. Cash records amount tendered and change.
- No partial payment over time.
- A mistaken payment is fixed by a refund (later), not by editing or voiding.
- Revenue reports sum payments, not bills.

## 5. Who can do what

| Action | Waiter | Cashier | Admin |
|---|:--:|:--:|:--:|
| Create and edit orders, mark served, cancel | yes | yes | yes |
| Request bill | yes | yes | yes |
| Settle (take payment) | no | yes | yes |
| Apply discount | no | yes, up to the maximum | yes |
| Reserve a table | no | yes | yes |
| Enable or disable a table | no | no | yes |
| Manage menu, tables, users | no | no | yes |
| Mark an item unavailable | yes | yes | yes |

- `created_by` always comes from the login token, never from the request.
- Manager approval by PIN for sensitive actions: later.

## 6. Numbering and records

- Orders get a readable number `ORD-n`.
- Every cancel and discount stores a reason and who did it.

## 7. Money handling

- Totals are calculated in integer paise in code, not floating point. The database column stays `DECIMAL(10,2)`.

## Deferred

Shifts and cash drawer, refunds, manager PIN override, kitchen tickets, transfer and merge tables, customers and loyalty, PIN login, modifiers.
