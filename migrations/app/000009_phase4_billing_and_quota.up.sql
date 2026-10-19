-- Phase 4: Billing Payment Transactions and Quota Tracking
CREATE TABLE IF NOT EXISTS payment_transactions (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES "organization"("id") ON DELETE SET NULL,
    user_id TEXT NOT NULL,
    order_id TEXT NOT NULL UNIQUE,
    provider TEXT NOT NULL CHECK (provider IN ('midtrans', 'stripe')),
    plan TEXT NOT NULL CHECK (plan IN ('growth', 'enterprise')),
    amount NUMERIC(14, 2) NOT NULL,
    currency TEXT NOT NULL DEFAULT 'IDR',
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'settled', 'expired', 'failed')),
    payment_url TEXT,
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_transactions_org ON payment_transactions(organization_id);
CREATE INDEX IF NOT EXISTS idx_payment_transactions_user ON payment_transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_payment_transactions_order_id ON payment_transactions(order_id);
CREATE INDEX IF NOT EXISTS idx_projects_organization_id ON projects(organization_id);
