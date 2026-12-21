-- ---------------------------------------------------------------------------
-- Items 626.1-626.3 (ask 626, the owner's "I want a billing panel only for me.
-- I will charge client from that or give receipt"): the platform operator's own
-- bills to clients (engines/platform_billing.go).
--
-- Control-plane tables in public, like public.saas_invoices: they are the
-- operator's books with a client, never the client's own. A client can be one
-- on this ERP (tenant_id) or anyone else (tenant_id blank).
--
-- seller, client and lines are kept on the bill as they were on the day, so a
-- GSTIN or address added later never changes a bill already given.
--
-- Additive and safe to run twice.
-- ---------------------------------------------------------------------------

-- The operator's own business details. One row.
CREATE TABLE IF NOT EXISTS public.platform_billing_profile (
    id         SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    data       JSONB NOT NULL DEFAULT '{}',
    updated_by VARCHAR(200) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One number series per prefix and financial year.
CREATE TABLE IF NOT EXISTS public.platform_bill_counters (
    series      VARCHAR(8) NOT NULL,
    fiscal_year VARCHAR(9) NOT NULL,
    last_no     BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (series, fiscal_year)
);

CREATE TABLE IF NOT EXISTS public.platform_bills (
    id            BIGSERIAL PRIMARY KEY,
    bill_no       VARCHAR(20) NOT NULL UNIQUE,
    bill_date     DATE NOT NULL,
    due_date      DATE,
    title         VARCHAR(20) NOT NULL,
    tenant_id     VARCHAR(100) NOT NULL DEFAULT '',
    client_name   VARCHAR(200) NOT NULL,
    client        JSONB NOT NULL,
    seller        JSONB NOT NULL,
    lines         JSONB NOT NULL,
    place_of_supply VARCHAR(2) NOT NULL DEFAULT '',
    interstate    BOOLEAN NOT NULL DEFAULT FALSE,
    taxable_paise BIGINT NOT NULL CHECK (taxable_paise >= 0),
    cgst_paise    BIGINT NOT NULL DEFAULT 0,
    sgst_paise    BIGINT NOT NULL DEFAULT 0,
    igst_paise    BIGINT NOT NULL DEFAULT 0,
    total_paise   BIGINT NOT NULL CHECK (total_paise > 0),
    notes         TEXT NOT NULL DEFAULT '',
    status        VARCHAR(12) NOT NULL DEFAULT 'issued' CHECK (status IN ('issued', 'cancelled')),
    cancel_reason TEXT NOT NULL DEFAULT '',
    cancelled_by  VARCHAR(200) NOT NULL DEFAULT '',
    cancelled_at  TIMESTAMPTZ,
    created_by    VARCHAR(200) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_platform_bills_client ON public.platform_bills (lower(client_name), id DESC);

-- Money received against a bill. Each one is a receipt with its own number.
CREATE TABLE IF NOT EXISTS public.platform_bill_payments (
    id            BIGSERIAL PRIMARY KEY,
    receipt_no    VARCHAR(20) NOT NULL UNIQUE,
    bill_id       BIGINT NOT NULL REFERENCES public.platform_bills (id),
    paid_on       DATE NOT NULL,
    amount_paise  BIGINT NOT NULL CHECK (amount_paise > 0),
    mode          VARCHAR(30) NOT NULL,
    reference     VARCHAR(100) NOT NULL DEFAULT '',
    status        VARCHAR(12) NOT NULL DEFAULT 'received' CHECK (status IN ('received', 'cancelled')),
    cancel_reason TEXT NOT NULL DEFAULT '',
    cancelled_by  VARCHAR(200) NOT NULL DEFAULT '',
    cancelled_at  TIMESTAMPTZ,
    created_by    VARCHAR(200) NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_platform_bill_payments_bill ON public.platform_bill_payments (bill_id);
