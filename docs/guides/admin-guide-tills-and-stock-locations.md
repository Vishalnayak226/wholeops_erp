---
doc_id: DOC-C44AC5B356-12
title: Admin Guide: Tills and stock locations
type: procedure
status: draft
owner: documentation-maintainer
approvers: [documentation-maintainer, documentation-maintainer]
audience: [maintainers, documentation-maintainer]
applies_to: source documentation; scoped release acceptance required
authority: transition-copy
confidentiality: internal
last_verified: 2026-12-02
review_by: 2026-12-31
supersedes: none
superseded_by: none
verification_scope: metadata and lifecycle classification; domain acceptance pending
---

# Admin Guide: Tills and stock locations

Continues [Part 2: Settings, numbering and batches](admin-guide-settings-numbering-and-batches.md) of the [Admin Guide](admin-guide.md). It starts with offers, coupons and referral rewards at the till.

#### B.3.0.1 Setting up POS offers

Offers are ordinary records, not a code change: create an **Offer** (Super Admin or Store Manager) and it applies at every till on the next sale — there is nothing to deploy, restart, or push to the POS.

Fill in the name, pick the **Offer Type**, set **Applies To**, and set **Status** to Active. The form shows only the boxes your chosen type uses (215.9); a box another type uses is hidden and ignored.

| Offer Type | Fill in | Means |
|---|---|---|
| Percentage Off | Discount % | Takes that % off whatever the offer applies to |
| Flat Off | Discount amount | Takes a fixed rupee amount off (never more than the thing is worth) |
| Buy X Get Y | Buy qty, Get qty, Get % off | "Buy 2 get 1 free", or "buy 2, get the 3rd at 50% off". The **cheapest** qualifying units are the ones got. **Get % off** blank is free |
| Buy A Get B | Buy qty, Get qty, Get items, Get % off | "Buy a shirt, get a tie free": buy from what **Applies To** names (list A), get from **Get items** (list B). B units are taken cheapest first, and a unit is never both bought and got |
| Bundle Price | Bundle qty, Bundle price | "Any 3 for ₹999". The **most expensive** qualifying units are bundled first |
| Spend Slabs | Slabs | "Spend ₹2,000 get ₹200 off, ₹5,000 get 10% off": `2000=200; 5000=10%`. The highest slab the spend reaches applies, to what the offer covers |
| Quantity Slabs | Slabs | The same by units: `3=5%; 5=15%` is 5% off for 3 or 4 units and 15% for 5 or more |
| Item Price Slabs | Slabs, Slab by | A discount by the item's own price (663.1): up to ₹500 is 5%, ₹500 to ₹1,000 is 10%, above ₹1,000 is 15%. See *Item Price Slabs* below |
| Fixed Price | Offer price | Every unit it covers sells at that price. A unit already cheaper keeps its price |
| Combo | Combo lists, Offer price | "One kurta + one dupatta for ₹1,499": one list per line (codes by commas), one unit from each list together at **Offer price**. Needs two lists or more. **Applies To** is hidden (the lists say what is covered); the dearest units are combined first |
| Gift With Purchase | Gift item, Gift qty, Buy qty | See *Gift With Purchase* in the Items, printing and stock guide |
| *Giving an ordinary item free* | | A gift is free only when its item type is one the till does not sell (a promo item). To give an item you also sell, use **Buy A Get B** at 100%: **Try it** says *Charged, not free* when a gift would be charged |
| Bonus Points | Bonus per, Bonus points | Extra loyalty points, not a discount (below) |

In **Slabs**, steps are separated by `;` or new lines, each `from=value`; a value ending in `%` is a percentage, otherwise rupees.

**Item Price Slabs** (663.1). Each slab is a row: **From**, **Up to**, what it gives (*% off*, *Rs off* each piece, or *Rs price* to sell at), an optional **max Rs** for each piece, and a tick to switch that slab off without losing it. Saved as text such as `0-500=5%; 500-1000=10%; 1000+=15%`.

- **The edge belongs to the lower slab:** ₹500.00 is 5% and ₹500.01 is 10%. The rate is on the whole price of the piece, not only the part above the edge.
- **Slab by** *Each piece* (the usual) judges one piece's price: two pieces of ₹300 are 5% each. *Whole line* judges price × quantity: the same two make ₹600, so 10%.
- Slabs that overlap are refused on save. A gap is allowed, and a price in the gap gets nothing; the form says so.

**Try it** (under the offer form) prices a sample bill with what is on the form, before you save it: type an item and a price on each line, press **Try**, and it shows what each line gets, or why nothing is off. An offer you are editing counts once, as the form has it now. Other offers that are running are shown beside it, and **to pay** takes them off too.

**Pause and Resume.** On the offer list, press **Pause** on a running offer, or tick several and press **Pause** above the list. A paused offer shows *Inactive* and stops at the till from the next bill; nothing else on it changes. **Resume** starts it again. Neither needs a new approval when offer approval is on, as long as the terms are the same.

**Applies To** decides which part of the sale the offer works on, and the **Scope Value** box changes to match as soon as you pick it:

| Applies To | Scope Value | The offer covers |
|---|---|---|
| All products (whole bill) | (not used) | The whole sale |
| One item | Pick the item | That one combination |
| Category | Pick from the categories already on your items | Every item whose **Category** is that value |
| Product group | Pick a PIM **Product Group** | Every product in the group. A *Dynamic* group follows its rules, so products joining or leaving the group join or leave the offer automatically |
| Combination list | Type the Combination IDs (or barcodes), separated by commas or one per line, or use **Search an item to add** under the box | Exactly those combinations |
| Design list | Type the Design IDs or design numbers, separated by commas or one per line, or use **Search a design to add** under the box | Every combination of those designs, so "10% off these 40 designs" is one offer |

The search under a list box finds an item by its name, Design No, Combination ID or barcode (every word you type must match). Picking a result adds its code to the box: the Combination ID, or in a **Design list** the item's design. A code already in the list is not added twice. For hundreds of codes, use **Bulk Import › Item lists** (below).

The menu names changed on 2026-12-01 (388.1); what is saved did not. **All products (whole bill)** is saved as *Bill*, **One item** as *Item*, **Combination list** as *SKU List* and **Design list** as *Design List*. Exports, the Item lists file and older offers use those saved names.

**Get items**, **Exclude items** and each line of **Combo lists** take Combination IDs, barcodes and design numbers mixed. Each has its own search under it: a pick adds the Combination ID, and in **Combo lists** it goes on the last line (press Enter in the box to start the next list).

Product Groups are made under **Setup → PIM → PIM Product Group**. From the offer form, pick **Product Group** in **Applies To** and press **New product group** under the group box: the Product Group list opens in a new tab, so the offer you are filling in stays as it is. Press **New** there, name the group, choose *Static* (add the products) or *Dynamic* (set its rules) and save. Back on the offer tab, click the group box again and the new group is in the list. If a group is later deactivated or deleted, offers pointing at it simply stop applying (they never spread to the whole bill).

Everything else is an optional condition, and they all have to be true at once:

- **Minimum Bill Amount / Minimum Qty** — the "spend ₹2000 and get…" family.
- **Coupon Code** — leave blank and the offer applies automatically; fill it in and it only applies when the cashier types that code.
- **Only with a coupon** (663.2) — *Yes* keeps the offer off every bill until a coupon that gives it is typed. Make such coupons under **Loyalty → Coupons** or **Generate coupons**: choose **Offers** as what the coupon gives and pick one offer or more. So one coupon can give a % off, a slab offer and a free gift together, and each customer can hold a code of their own.
- **Paid by** (663.8) — *Cash*, *Card*, *UPI*, or a tender's own name; blank is any. The offer comes on when the cashier picks that payment and the till shows the new total before the money is taken. A bill split between a listed and an unlisted way of paying does not get it. Correcting a bill's payment afterwards (**Edit bill**) does not change its offers.
- **Customer Tier** — restricts the offer to one loyalty tier. Renaming the tier (CRM › Tiers) renames it here too. Note a walk-in with no customer on the sale has no tier, so these never apply to anonymous sales.
- **Customer Tag** — restricts the offer to customers carrying that tag (blank = everyone). A sale with no customer never matches a tagged offer.
- **Offer Type = Bonus Points** (Stage 146.2.1) — gives extra points, not a discount. **Bonus per** *Spend* (**Bonus points** per **Per ₹ spent** rupees on what the scope covers), *Unit* (per unit) or *Bill* (once per bill). Valid dates, tier, minimums and Priority work as above; *Stackable = No* ends the bonus list at that rule. Base points always apply; bonus points wait and expire like them, one ledger line per rule. Nothing changes until such an offer exists.
- **Stores** — the store picker (Admin Guide *Choosing stores*): **All stores** (every store, including ones opened later), or **Chosen stores**, ticked one by one or by region or state. It is saved as store codes separated by commas. Applies to every offer type.
- **Valid From / Valid To** — leave either blank for open-ended.
- **Days** — *Mon-Fri*, *Sat, Sun*, *Weekend*, *Weekdays* (blank = every day). **From time / To time** — the hours it runs, in the business's time zone (blank = all day); *22:00* to *02:00* runs over midnight. A day or time that does not read is refused on save.
- **Exclude items** — SKUs or design numbers that never take the offer, even a whole-bill one.
- **Uses in total / Uses per customer** — a use is a paid bill the offer gave something on, a free gift included. A per-customer limit needs a customer on the bill, so a walk-in sale never gets such an offer. The last use goes to one bill only: if two tills reach it together, the second is told to price the bill again (`POSOFF-0613`).
- **Budget (Rs)** (663.6) — the most the offer may give away in all. The bill that would pass it does not get the offer. A return does not give budget back.
- **Keep margin %** (663.6) — the offer never takes an item below its cost plus this margin; what would go below is trimmed. Blank is no floor and 0 is never below cost. An item with no cost has no floor.
- **Maximum Discount Cap** — the safety net on a percentage offer ("20% off, up to ₹500").
- **Priority** — lower numbers are considered first.
- **Stackable** — *Yes* lets later offers apply on top; *No* means once this one applies, nothing after it does. Use **No** for a headline offer you don't want combined with anything else.
- **Group (best one wins)** (663.5) — offers with the same group name compete, and each item gets the one that saves most. Offers in different groups, or in none, add up as before.
- **% taken on** (663.5) — *Full price* (the usual), or *What is left* after the offers before it: 10% then 15% on ₹1,000 is ₹250 off on the full price and ₹235 off on what is left.
- **Vendor**, **Vendor pays** (663.9) — for an offer a vendor shares the cost of: *% of the discount*, *Rs per piece* or *Fixed Rs*, with **Most they pay (Rs)**. It changes nothing on the bill. See *Offers a vendor pays for* in the purchasing guide.

Three behaviours worth knowing before you design a promotion:

- **A non-stackable offer stops the stack.** Combined with Priority, that's how you say "this offer instead of the others, not as well as."
- **A sale can never go below zero.** If offers add up to more than the bill, the discount is capped at the bill.
- **To switch an offer off, set Status to Inactive** — it stops applying immediately, and you keep the record and its history. Don't delete it.

**Offers need approval** (Configuration → CRM, `crm.offer_approval`, off; 663.6). On: set an **Offer** rule in **Settings → Approval Rules** first. A new offer, or a change to any box but its name and status, waits as Draft for that approver, who reads the change in words (*Discount % 10 → 20*). **A live offer you change is off the till until it is approved**, so change it outside trading hours or make a new one. Switching an offer off never waits. An uploaded offer follows the same rule.

**Uploading offers (215.10).** Offers list → **Bulk Import**. The **File** box picks what the CSV holds:

- **Offers**: one row per offer, one column per box (**Download Template CSV** and **Download Column Guide** give them). A row with an `id` updates that offer; a blank cell keeps what it had.
- **Item lists**: the long lists, one code per row, in three columns: `offer` (its id or name), `list` and `code` (an SKU, barcode or design number). `list` is **Applies to** (the offer's Combination list or Design list), **Get** (Buy A Get B), **Exclude**, or **Combo 1**, **Combo 2** ... Each list the file names **replaces** that list on the offer; lists it does not name stay as they were. **Download Template CSV** gives an example.

**Preview (no changes written)** checks the file first: an Item lists preview shows each change as *offer · list: codes before → codes after*. **Process Import** saves. A code that is no item or design, a list the offer's type does not use, or a design in a Combination list is refused by row number. An offer with any refused row is left as it was, whole; fix its rows and upload again. Uploads need the right to change offers.

**Three kinds of discount (215.5, 215.11).** A bill keeps three discounts apart, applied in this order:

1. **Item discount**: a line sold below its list price through the **%** button beside the line's price (shown to users with *pos.price_override*). The cashier gives a % off, ₹ off each or a new price.
2. **Offer discount**: the offers above and any issued vouchers.
3. **Bill discount**: the cashier's % or ₹ off the whole bill.

At the till all three show only in the **Savings** panel (387.1); a cart line shows price × quantity. GST is worked on what is left after all three. Each bill line stores its share of the bill discount, so the **Sales Register** (per bill), **Sales Itemwise Detail** and **Sales Discount Analysis** (per line) show **Item Discount**, **Offer Discount** and **Bill Discount** in their own columns. **Campaign Performance** and **Coupon / Voucher Usage Report** count offers and vouchers only, not the bill discount. Bills made before this change are split the same way from what they stored.

A line override is checked against the price-override approval slab. Both the line and the bill discount need a reason only above **Discount needs a reason above** (Configuration → Point of Sale; 5% as shipped, 100 never asks); a line's comes from the reason codes (category *Price Override*). The approval slab judges the cashier's own discounts together: a 9% line cut plus a 9% bill discount is judged as the 17% it is, not as two 9%s under a 10% slab. Offers are the business's own and are left out.

**A sale below cost** (Settings > Point of Sale; item 273.4). A line is below cost when one unit, after the cashier's price change and bill discount and without GST, is under the item's cost (moving average, else **Standard Cost**). Offers, vouchers, free gifts and items with no cost never count. The setting has three choices:

- **Goes through** (the default): nothing is checked.
- **Asks the cashier to confirm**: the till names the item and the cashier confirms before the sale completes.
- **Waits for a manager's approval**: the sale goes to the approver of the lowest **POSCart** approval rule (**Settings → Approval Rules**), the queue a large discount already uses. With no such rule there is no one to ask, so the sale is refused (`POSOFF-1373`): add a rule or choose another option.

An offline sale has already happened, so it is never stopped: it is recorded, and the manager who validates it on **POS → Offline Sales** sees it in the report. The till is told only which item is below cost, never the cost. **Reports → Sales → Sold below cost** lists every paid bill the check caught, with the booked cost and the loss. The cost and loss columns show to managers and finance only.

**Suggest as you type at the till** (Settings > Point of Sale, `pos.suggestions`, on; item 346.14). On: the item box, the **Mobile** box and the bill boxes (Return tab, **More… → Exchange**) list up to 10 matches as the cashier types; a number nobody has shows **No matching Customer** with **+ Create** (382.1). Off: they search only on Enter; the customer **Name** box still lists names. On also shows **Often bought with it** under the scan box (up to three items found on the same paid bills as the item scanned, at least three bills in the last 90 days, counted once a day per store group: a store's cluster, else the store alone; 496.10) and, under **Customer details**, the items on the customer's recent bills and the category they buy most. A till picks up the change when it is reloaded or signed in again.


**Issued vouchers at the till** (Stage 73.2.10). A **Voucher** (Loyalty → Coupons, or a bulk CSV of codes; screens call it a coupon) is a code you hand out: *Flat* or *Percentage*, with **Max Uses**, an **Expiry Date**, and optionally **Restricted to Customer**, **Valid From** and **Where it can be used** (*Any*, *POS* or *Online* — blank is Any). A cashier types it into the till's **Coupon code** box; a code no Offer claims is looked up as a voucher, applied after the offers (one voucher per bill), shared across the lines like an offer so it reaches the GST and any later return the same way, and used up only when the sale posts. The panel tells the cashier why a voucher was refused. Max Uses is enforced under a row lock, so the last use cannot be spent twice.

**Coupon rules, approval and printed coupons** (ask 403, 397.2, 397.3). A coupon also takes **Max discount Rs** (caps a % coupon), **Min bill Rs**, **Uses per customer**, **Stores**, **Cities**, **Brands** and **Categories** (comma lists, blank = all) and **Not with offers**. Each use is kept in `voucher_redemptions`.
- **Save checks** (`CRMPLT-1133`): the discount is above 0, a % is 1-90, the expiry is after the start, a code is used once in any letter case, and once a coupon has been used its code and discount cannot change.
- **The code** (682.2): on **New Coupon** type your own, such as *SAVE15* (up to 40 characters, no spaces or commas), or leave it blank for the next number. The same rule holds for **Bulk Import** and **Generate coupons → My own**. It is fixed once saved.
- **Approval** (Configuration → CRM → **Coupons need approval**, `crm.voucher_approval`, off). On: set a **Voucher** rule in **Settings → Approval Rules** first. A new coupon, or a change to a live one's discount, limits or dates, waits as Draft for that approver, who sees the change in words (*Discount 10 → 20*). Coupons a campaign issues follow the campaign's approval.
- **Who sees codes** (**Roles that see full coupon codes**, `crm.voucher_code_roles`, default *Store Manager*; administrators always do). Other roles see a customer's, a campaign's or a generated coupon's code as ••••AB12 and cannot generate or print. An export of the coupon list (`COUPON_CODES_EXPORTED`) and each printed slip (`COUPON_PRINTED`) are logged.
- **Generate coupons** (Loyalty → Generate coupons) makes up to 500 at a time in one batch, on random codes (**Codes: Auto**) or on your own pasted list (**My own**, 682.1), and prints a slip each (User Guide §4.8). Both kinds count as private codes, so a role outside *Roles that see full coupon codes* sees them masked. Logged as `COUPON_BATCH_GENERATED`. When each code needs different terms, use **Coupons → Bulk Import** instead: a CSV with one row per code.
- **A coupon that gives offers** (663.2). **Discount** *Offers* and **Offers it gives** replace the amount: the coupon gives every offer picked, one use for all of them. It works at the till only, not in the web shop. The offers must exist and be *Only with a coupon*; their own limits, stores and dates still apply. A coupon whose offers give nothing on the bill is not spent.
- **Campaign budget.** A campaign's voucher has **Max off per bill Rs** and **Coupon budget Rs**: once its coupons' discounts, used plus held on open bills, reach the budget, the till refuses the rest.
- **Wrong codes** (403.5): 5 wrong coupon or gift card numbers in 10 minutes lock code entry for that user for 10 minutes (`CRMPLT-1134`, audit `COUPON_ENTRY_LOCKED`, which the security alerts watch). A server restart lifts a lock.
- **Referral rewards** (397.5, 663.10; **CRM → Referrals → Rewards**, or Configuration → CRM). The cashier types the friend's code in the till's coupon box and presses **Use**:
  - **The friend** gets a welcome coupon at once: *Rs off*, *% off* with a most in Rs (15%, at most Rs 1500), or *Offers*, with a minimum bill if you want one. 0 is none.
  - **The referrer** gets *Points*, *A coupon* with the same choices, or *Points and a coupon*. This is fixed when the referral is recorded, so a later change is for new referrals only.
  - **When:** *After the return window*, or *With the friend's first bill*, at once. Either way, a full return of that first bill takes an unused reward back.
  - **Limits** on rewards per customer, in a month and in all. 0 is no limit.
- **Referral codes** (683). One code a customer, made at the till, from a past bill, or on **CRM → Referrals → Codes** for one or many (User Guide §9D.10).
  - **On the bill:** Configuration → CRM → **Referral code on the bill** (`crm.referral_on_bill`). *When the customer has one* (default) prints it at the foot of the bill; *Every customer* also makes one with each paid bill; *Never* leaves it off. Walk-ins never have one. A reprint keeps the rest of the bill as it was first printed and shows the code as it is now. A print layout you saved needs the same `{fields.next_coupon}` text element as the coupon line, tall enough for two lines.
  - **Who may:** anyone who can see customers gives one customer a code. **Make codes** (many) needs the right to change customers, and **Send codes** the right to change campaigns.
  - **Sending:** each channel needs an active sender (**CRM → Settings → Senders**) and an Active marketing message with `{{referral.code}}` in it. SMS needs its DLT template ID and WhatsApp its approved name. A send is a campaign, so your **Campaign** approval rule, consent, quiet hours and limits apply.
- **Coupon on purchase** (397.4; Loyalty → Coupon on purchase, `COP`). A paid bill of **Bill of Rs or more** earns one coupon for the next visit: type, value, **Max discount Rs**, **Next bill min Rs**, **Starts after days** (0 = same day), **Valid for days**. **Brands** / **Categories** count only those lines; **Stores** limits where. **Send on** WhatsApp (blank), SMS, Email or None, with an optional **Message template** (`{{voucher.from}}` is the first day); use an approved WhatsApp template. Consent, quiet hours and limits apply. Of the Active rules a bill reaches, the highest bill wins; walk-ins earn none. A full return ends the unused coupon and its queued message (`COUPON_ENDED`). A print layout you saved needs a `{fields.next_coupon}` text element. A failed issue never stops the sale (error log: `coupon_on_purchase`).

#### B.3.0.4 Which locations a till may sell from (`Location.sellable`, Stage 53)

Every **Location** record carries a **Sellable** flag (`Yes` / `No`), next to its Type. It answers one question: *may a POS till ring up a sale here?*

It is deliberately **not** the same question as **Type**. A warehouse with a trade counter does sell; a shop being fitted out does not. Type is what the place *is*; Sellable is what it may *do*. Set them independently.

**What it gates — three places, all of them:**

| Where | Behaviour when `Sellable = No` |
|---|---|
| The **POS till** | The till sells from the working store at the top of the screen; a store with `Sellable = No` shows *Not a selling store* in the till's title bar (the whole sentence on hover) and offers no Open Session. |
| **Open Session** | Refused, with error `POSOFF-0245`: *"… is not a selling location — a POS till cannot sell from it."* |
| **Complete Sale** | Refused with the same error, independently of the session check. |

Checkout is checked separately from session-open on purpose. An **offline-queued sale replays through checkout without ever re-opening a session**, and a Location can be switched to `No` while a session is still open — neither case would be caught by a session-time check alone.

**How an existing location got its value.** The Stage 53.1 migration backfilled every Location that had no value:

1. A location that has **demonstrably sold before** — a `POSCart` or `POSSession` exists against it — was set to **Yes**.
2. Otherwise, a location typed **Store** was set to **Yes**.
3. Everything else was set to **No**.

Rule 1 exists because of a trap worth understanding before you audit this. The Stage 17.9 migration seeded a Location row for every location code already in use with a **hardcoded Type of `Warehouse`** — so on a tenant whose shops were never re-typed by hand, *every* Location is a "Warehouse". A naive "Store sells, nothing else does" backfill would have left such a tenant with **zero sellable locations and every till refusing every sale**. Rule 1 is what makes the migration a no-op for any till that was working the day before it ran.

> **Check this after the migration, do not assume it.** Run through Setup → Core → **Location** and confirm each shop you actually trade from reads `Sellable = Yes`. The backfill is evidence-based, not clairvoyant: a **newly opened shop that has never rung a sale and was typed `Warehouse`** comes out as `No` and will refuse to open a till until you change it. That is a one-field edit, and it is the correct direction to be wrong in — a refused sale is visible and fixable in seconds, whereas a sale silently booked against head office is neither.

**Three more things to know:**

- **An unregistered location code still sells.** A location code that has no `Location` record at all is permitted. Location is still a free-text column on most doctypes (Stage 17.9 deliberately declined to convert them to Link fields), so refusing unregistered codes would break tenants that never populated the master. Only an explicit `No` — or a `Location` record that resolves to "not sellable" — refuses.
- **A blank flag is derived, not ignored.** The field is optional (making it mandatory would have rejected a save of every pre-existing Location the next time anyone edited one). A Location saved without it is **stamped on save** — `Store` → `Yes`, anything else → `No` — so in practice every row carries a real value. That is also what lets the POS picker filter on `sellable=Yes` and get exactly the set the server would accept; a picker that offered a location checkout would refuse is precisely the drift the stamp prevents.
- **An explicit value is never overwritten.** If you set `Yes` on a warehouse, it stays `Yes`.

#### B.3.0.5 What a POS receipt says about your business (Stage 53)

The receipt header is built from **two master records**, not from anything typed at the till:

- **Location** → the shop's name and code.
- **Location → Legal Entity → LegalEntity** → the company name, **GSTIN** and state.

Plus the bill number, the date and time, and the cashier's username (taken from their resolved identity at checkout, never from the browser).

**Fill in the Legal Entity to get a tax-compliant receipt.** Setup → Core → **LegalEntity**, set `name`, `gstin` (the **State** then fills itself from the GSTIN, and **State Code** shows its short code, e.g. KA) and the address lines, then set **Legal Entity** on each selling Location — a Location left without a State takes its Legal Entity's. Until you do, the receipt prints the shop name and bill details but carries **no company name and no GSTIN**.

This degrades rather than failing, deliberately: a missing Location record, a Location with no legal entity, or an entity with no GSTIN each simply leave that line off. A receipt must always print — the alternative is a cashier holding a paid sale and no paper.

Both print paths build the same header: the server-side ESC-POS/HTML rebuild (`engines/qz_payload.go`, used whenever PrintBridge and a Receipt printer are set up) and the browser fallback. If you ever see them disagree, that is a defect — report it.

**A till role needs no rights on Location or Legal Entity (610.2).** The till reads its store's name, GSTIN and whether it sells from the server, for any store the user may work at. A role such as Store Keeper, with neither record type ticked, still gets the full header and its offline bill numbers; before, its browser receipt showed only the store code.

#### B.3.0.5a The bill's breakdown on the till, the finished bill and Sales History (641.1, 641.2)

The till's bill panel, beside the cart, shows every part of the bill while it is made: items at list price, savings (item discount, bill discount, offers, points), charges, round off, gift card, exchange credit, advance, and the GST inside. The finished bill and **POS → Sales History** show the same rows from `public/pos-bill-summary.js`, so the three never disagree. Sales History reads them from the saved bill (`breakdown` on `GET /api/v1/pos/bills/{id}/correction`): its lines at sale and list price, offers, GST split, round off and what each tender paid. **Charges** are lines whose item keeps no stock (a service such as alteration); bills saved from this release mark them (`not_stocked` on the line), and an older bill shows such a line under Items. Nothing to set up.

#### B.3.0.6 Refresh and Reset — what each one actually clears (Stage 53.17)

Support calls go wrong when these two are treated as the same button at two strengths. They are not. **Refresh** is the round-arrow icon at the top right of the shell. **Reset** is in the user menu at the bottom left, under **My Profile** (item 276.15 moved it there so it is not pressed by mistake).

**Refresh** (`sync-btn`) re-fetches labels and the registered-doctype list, then re-renders. Nothing else is touched. It is the right answer to *"I renamed a field and cannot see it"*.

**Reset** (`reset-btn`) clears, in this order:

1. Every `erp_swr_*` entry in **sessionStorage** — the stale-while-revalidate cache behind every record list and field-metadata read. This is the cache that actually makes a screen lie.
2. `erp_nav_state` in localStorage, so the sidebar rebuilds from the fresh doctype list rather than a remembered shape that may name retired screens.
3. The signed-in person's **kept work** (items 446.1-446.3): every `erp_keep:<tenant>:<user>:*` key in localStorage - the half-typed PO, the half-filled New goods receipt, and what was typed on a receipt's step. The screens write these as the person types and as the page hides, so a reload or a closed tab draws the work again; saving drops them. Reset forgets the writers first, so the screen code it is about to drop cannot write the work back. Another person's kept work on the same browser is left alone.
4. The in-memory `state` caches (doctypes, field metadata, fetched rows, labels, permissions), re-fetched immediately afterwards.
5. The POS till's in-memory state, via `clearPOSTillState()` — called through `window` because `view-pos.js` is lazy-loaded (BLD-041) and may not be present at all.
6. **The lazy view modules themselves** — the registry is cleared *and* a `reset=<timestamp>` param is added to the next `import()`, because clearing the registry alone would re-fetch the identical URL straight out of the browser's HTTP cache.

**Tell users plainly that a browser reload is not a substitute.** F5 re-runs the app against the same sessionStorage and localStorage, so the stale copy is read straight back in. Reset is the only path that drops those copies before rebuilding. F5 also puts back the screen the user had open: its filters, typed boxes, ticked rows, the report or search last run, and an open dialog (item 513, kept in that tab only). A user who wants a screen back on its defaults closes it (opens another screen) or presses Reset.

**What F5 paints while it reloads (item 488).** As a tab reloads it keeps one copy of what was on screen in its own sessionStorage (`erp_shell`): the page, the menu's shape, the top bar, the tab title and the stylesheets the screen used. The next load paints that copy, fully styled, before its first frame (`theme-boot.js`), and swaps in the live screen once its names are in, at most a second later. The copy takes no clicks, is used once and then dropped, is never shared between tabs or people, and is discarded if a release came in between. It is a picture of the screen, not data the app reads back, so it has no bearing on stale data or on Reset.

**Three deliberate non-actions**, each of which has been asked about:

- **It does not sign the user out.** The token, role and username in localStorage are untouched. Resetting a screen must not eject a cashier mid-shift; that is what Sign Out is for.
- **It does not reset the theme.** A personal preference is not stale data. Each user picks their own (Soft grey, Ink, Porcelain, Indigo or Dark, item 667.1) and it is saved on their user record, not only in the browser. A client's own accent colour (App branding) still colours the buttons in every theme.
- **It refuses to run while offline POS sales are queued.** `erp_pos_offline_queue` holds *completed sales that have not reached the server*. They are not cache, and clearing them would destroy them, so Reset blocks with a message naming the count rather than proceeding — the same posture `closePOSSessionFlow` already takes. Let them sync, then Reset.

> **Deploy note.** Lazy view modules are versioned by `VIEW_MODULE_VERSION` in `public/app.js`, which must be kept **in step with `index.html`'s `app.js?v=N` and `db.js?v=N`** on every release. Release gate G4 bumps all three. Before Stage 53.17 the lazy modules had no cache-busting at all, so the shell could update while the screens a user actually looks at kept running the previous deploy's code. A module loads another with its own `?v=` (`import('./x.js' + new URL(import.meta.url).search)`), never a static `import`, and a test fails on any unstamped script (297.1). Open tabs then reload themselves at the next safe moment (admin guide C.2.1).

#### B.3.0.6a POS, Goods Receipt and Returns on a phone or at 200% zoom (370.5)

Nothing to set up. Below 760 px wide or 520 px tall (a phone, or a 1366x768 screen at 200% zoom), the POS sale page, Goods Receipt and Returns move the boxes used less into one **Details** button and keep each item row to one line, so the items start on the first screen (User Guide, getting started, *Any window size, any zoom*). Fields keep their names, so nothing a till saves or prints changes. On every size, Goods Receipt's **ASN**, **Rejected / damaged** and **Weight & size** open as popups; a catch-weight item turns **Weight & size** amber. When staff say a box is "missing" on a phone, it is under **Details**.

**Lock an idle till** (Settings > Point of Sale, `pos.till_idle_lock`, off; item 652.1). Off: a registered till never locks by itself, and one already locked opens on the next load. On: it locks after the minutes in **Shared phone: lock after**, until someone enters their name and PIN. **Use password** on the lock signs out to the normal sign-in, for a forgotten PIN and for administrators, who have none.

#### B.3.0.7 Stock locations — what sells, store by store (Stage 85.B)

**Inventory → Stock Locations** (Super Admin). Stock inside a store sits in named locations; this is the master that names them, says which sell and says which each store uses. It is part of the ERP, not the WMS: a client without the warehouse module has all of it.

| Location | What it is | Sells? | Physically in store? |
|---|---|---|---|
| **Main** | the selling stock | always | yes |
| **Inward** | received (goods receipt or transfer in), not yet on sale | never | yes |
| **In-Transit** | sent on a transfer, not received yet | never | **no** |
| **QC Hold** | waiting for a quality check | **your choice** | yes |
| **Damage** | damaged stock | **your choice** | yes |
| **On Hold** | held by a hold code (recall, dispute) | never | yes |
| **Purchase Return** | set aside for the vendor (warehouses) | never | yes |
| your own (*Alteration*, *Display only*, *At repair*…) | stock kept away from sale | never | **your choice** |

- **Names, store kinds, "for new stores" and "in use"** are editable on every location; **+ New Location** adds your own. A location still holding stock cannot be switched off or taken from a store (`STKLOC-0861`) — move the stock out first (**Inventory → Move Stock**).
- **By transaction (ask 432):** Move Stock and New Transfer can load a GRN's or a transfer's items by its number. Loading needs the same rights as saving - create on *StockMove* (Move Stock) or *TransferOrder* (New Transfer) - and the store that holds the stock; a user limited to some stores cannot load another store's receipt (`STORE-0855`). For a transfer (ask 507) it also loads an **ST** (Move Stock) number, and **Current stock** loads everything the From store has available (`?for=transfer&current=1&store=<From>`). Every line loaded for a transfer is capped at what that store has available now (`inventory_availability.available`), and an item it has none of is left out.
- **Stores tab:** which locations each store uses. A store never saved here uses every location marked for new stores; Main is always on.
- **Transactions tab:** each transaction's from / to. **Goods Receipt** and **Transfer In** "to" can be **Inward** (goods are checked before they go on sale) or one of your locations; the receipt lands there in the same transaction. The rest show how they work (a sale takes Main, then any location marked sellable; a sales return goes where its QC result sends it). Every stock movement records the location it went into or came out of by these settings (459.3), so **Stock on Hand** shows **Store** and **Location** apart, **Reports → Stock Ledger** has a **Location** column beside **Store**, and the catalog's Current Stock Summary, Current Stock Itemwise Detail, Inventory by Location Summary and Stock Valuation Summary give one row per store, location and item. Their totals are the same as before. Older movements get their location from the *Stock ledger location* heal (Settings › Data Healer).
- **What "sellable" changes:** the available-to-sell figure everywhere (till, online channels, sourcing, reports, the public API) counts Main plus QC Hold / Damage when you mark them sellable, and a sale that is short in Main takes the rest from them. A sale can never take stock held in your own locations or under a hold code.
- **Corrected at the Stage 85 release — available-to-sell rises where you have damaged or QC stock.** QC Hold and Damage were subtracted from the good stock's figure although they were never part of it (a store with 10 good and 2 damaged showed 8 sellable). They are now counted only if sellable. Expect higher, correct figures on the till and the channels for those items.
- **The WMS follows it:** a bin's condition Good / Damaged / QC-Hold / RTV moves the units into Main / Damage / QC Hold / Purchase Return, and the Bin Conditions screen shows the ERP names.
- **Physically in store? (Stage 107):** says whether a location's stock is on the premises. In-Transit never is - it is already left out of the store's on-hand. For your own locations choose **Not in the store** for stock that has left the building but is still yours (at a repair shop, out for alteration): a **stock count** then does not expect it on the shelf, so it is not reported short. It does not change what sells.
- **Reports:** *Stock by Location*.

## Bulk Billing (POS → Bulk Billing)

A store bills up to 1,000 bills from one Excel file (user guide §4.11.1). There is nothing to set up.

- **Who sees it:** every role that sees **POS / Billing**. A user bills only at their own stores, and their till must be open.
- **Rules:** each bill goes through the till's own checkout, so stock, offers, GST, the discount approval slab, the below-cost rule, the cash limit and the bill number series apply as they do to a sale rung up by hand. A bill over the approval slab waits in **Approvals**.
- **New customers:** a phone number not on file adds a customer, if the role may create customers. If not, the check says so and leaves the bill out.
- **Time:** a bill's time is when it was made. A file cannot set or backdate it.
- **One file at a time** per store. If the server restarts, the file shows **Interrupted**; **Continue** bills the rest.
- **Audit:** each file is one `POS_BULK_BILLS` entry in the audit log. The Excel file is kept with its result for as long as **Settings → Platform → Import file retention** says (0 keeps it).
