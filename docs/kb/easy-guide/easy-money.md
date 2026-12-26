---
title: Money
section: Easy Guide
order: 12
summary: Who owes money, who must be paid, what tax is, and how the books stay right.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-MONEY
type: procedure
status: draft
owner: documentation-maintainer
approvers: [documentation-maintainer, documentation-maintainer]
applies_to: source documentation; scoped release acceptance required
authority: canonical
confidentiality: internal
review_by: 2027-03-16
supersedes: none
superseded_by: none
verification_scope: menu and button names checked against the screen source on 2026-12-16 (ask 558); business acceptance pending
topic_type: tutorial
module: finance
task: Record bills and payments
prerequisites: None
screens: [finance, vendor-invoices, payment-proposals, sales-invoices, journal-vouchers, finance-notes, bank-reconciliation, bank-files, einvoice, tds, tds-certificates, expenses, assets, module:finance]
---

# Money

This chapter is about money coming in, money going out, and the books that
remember it. The menu is **Financial Accounting**.

Good news: **the ERP writes most of the books by itself.** Every sale and every
receipt makes its own entry. People check, pay and fix the few odd ones.

## Words to know

| Word | Meaning |
|---|---|
| **Account** | A named box for money, such as Cash, Sales or Rent |
| **Debit** and **credit** | The two sides of every entry. They are always equal |
| **Ledger** | The list of every entry |
| **Payable** | Money **you** must pay |
| **Receivable** | Money **others** must pay you |
| **GST** | Tax on what you sell. You collect it and pass it to the government |
| **TDS** | Tax you keep back when you pay somebody, and pay to the government for them |
| **Trial balance** | The test that both sides are equal |

> **Example.** You sell a T-shirt for ₹500 cash. Two things happen: **Cash** goes up by 500,
> and **Sales** goes up by 500. One event, two sides. That is why the books
> always balance. The tax part is then put in its own box.

## Say yes or no

Big or risky things wait for a second person. This is called **approval**.

1. Open **Financial Accounting → Approvals**. It lists what waits for you.
2. Click the document's number and read it.
3. Click **Approve** or **Reject**. If you say no, write why.

> [!WARNING]
> Never approve what you did not read. Your name stays on it for ever.

## Pay a vendor's bill

The ERP compares three papers: what you **ordered**, what you **received**, and
what the vendor **asks for**. All three agree? Then pay.

1. Open **Financial Accounting → Vendor Invoice**. A posted goods receipt has
   already made the bill for you.
2. Click **Match**.
3. It says **Matched**? Click **Pay**. You may pay a part now and the rest
   later.
4. It says **MismatchHold**? Something does not agree. Ask the vendor, or
   correct the bill.

**Many bills on one day?** Open **Payment Proposals**, click **+ New Proposal**,
tick the bills and click **Create Proposal from Selected**. After approval,
click **Bank file** and upload that file to the bank.

## Sell now, get paid later

1. Open **Financial Accounting → Sales Invoice** and click **+ New Sales
   Invoice**.
2. Pick the customer, add the items and save.
3. Click **Post**. Now the customer owes you.
4. When the money comes, click **Settle**.

To see who owes you, open **Reports → Finance → Receivables Ageing**.

## Compare with the bank

Once a week, check that the bank and the ERP tell the same story.

1. Open **Financial Accounting → Bank Reconciliation** and pick the account.
2. Load the bank's statement file.
3. Click **Exact match**. The ERP pairs the easy ones.
4. For each line left over, click **Find match**, or click **Explain** and say
   what it is, such as a bank charge.

## Fix a mistake in a bill

You never rub out a posted bill. You add a note that corrects it.

| Note | When |
|---|---|
| **Debit note** | The vendor asked for too much |
| **Vendor credit note** | The vendor gives you money back |
| **Customer credit note** | You give a customer money back |

## Close the month

Closing a month is like handing in homework. After that nobody changes it.

1. Open **Financial Accounting → Accounting Periods**.
2. Click **Close tasks**. Each person signs the job they finished.
3. Click **Close period**.

Found a mistake later? Click **Request reopen** and say why.

## Is everything equal?

Open **Financial Accounting → Trial Balance**. *Balanced* means both sides are
the same. Not balanced? Tell the accountant at once.

## Things the business owns

A computer, a fridge, a delivery van: these are **fixed assets**. They lose a
little value each year. Open **Financial Accounting → Fixed Assets** to add one,
say who has it, move it or sell it. Print a tag for each one, then scan the tag in
**Asset Lookup** to see where it belongs. Once in a while, start an **Asset Count**
and scan everything in one place to see what is missing.

## Every screen in Financial Accounting

| Screen | What it is for |
|---|---|
| **Home** | Money in one look |
| **Approvals** | Everything waiting for your yes |
| **Trial Balance** | The test that the books are equal |
| **Chart of Accounts** | The list of all accounts |
| **Accounting Periods** | Open and close months |
| **Close Tasks** | Jobs to do before a month is closed |
| **Exceptions** | Odd things in the books that someone must explain |
| **Journal Vouchers** | An entry made by hand. For accountants |
| **Tally Opening** | Bring the old numbers from Tally, one time |
| **Vendor Invoice** | Bills from vendors |
| **Payment Proposals** | Pay many bills together |
| **TDS** | Tax you kept back, and when to pay it |
| **TDS Certificates** | Proof of that tax, for each person |
| **Debit Notes** | Ask a vendor for money back |
| **Vendor Credit Notes** | The vendor's own note that gives money back |
| **Sales Invoice** | Bills to customers who pay later |
| **Customer Credit Notes** | Give money back to a customer |
| **E-Invoice (IRN)** | Bills the government's system must stamp |
| **E-Invoice Settings** | Switch that on and set it up |
| **Bank Reconciliation** | Compare the bank with the ERP |
| **Fixed Assets** | Things the business owns |
| **Asset Lookup** | Scan a tag and see whose it is |
| **Asset Counts** | Check that everything is still there |
| **Leases** | Things the business rents for a long time |
| **Progress** | How far a long job is, and how long it took |

## Check yourself

1. A vendor's bill is not paid yet. Payable or receivable? *Payable.*
2. Which three papers must agree? *Order, receipt and bill.*
3. A posted bill is wrong. Do you delete it? *No. You add a note.*
