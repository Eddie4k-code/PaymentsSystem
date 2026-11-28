CREATE TYPE entry_direction as ENUM ('credit', 'debit');

-- Accounts Table that holds money: a users wallet
-- system account, like the bank account that deposits come from

CREATE TABLE accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- the user from the auth service; NULL for system accounts
    owner_id uuid,
    name text NOT NULL CHECK (name <> ''),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    normal_balance entry_direction NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, currency)
);

CREATE INDEX accounts_owner_id_idx ON accounts (owner_id);

-- The Journal is one row per movement of money.

create TABLE transactions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    description text NOT NULL CHECK (description <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- one line of a transaction: an amount debited or credited to an account

create table entries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    transaction_id uuid NOT NULL,
    account_id uuid NOT NULL,
    direction entry_direction NOT NULL,
    amount bigint NOT NULL CHECK (amount > 0),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    created_at timestamptz NOT NULL DEFAULT now(),
    -- an entrys currency must match its account currency
    FOREIGN KEY (account_id, currency) REFERENCES accounts (id, currency)
);

CREATE INDEX entries_transaction_id_idx ON entries (transaction_id);

CREATE INDEX entries_account_id_idx ON entries (account_id);


-- a transaction must have entriers, and its debits must equal its credits
-- In every currency checked at COMMIT once all the entires exist.

CREATE FUNCTION check_transaction_balance() RETURNS TRIGGER 
LANGUAGE plpgsql AS $$
DECLARE tx_id uuid;
BEGIN
    IF TG_TABLE_NAME = 'transactions' THEN
        tx_id := NEW.id;
    ELSE
        tx_id := NEW.transaction_id;
    END IF;

    if not exists (select 1 from entries where transaction_id = tx_id) then
        RAISE EXCEPTION 'Transaction % has no entries', tx_id
            USING ERRCODE = 'check_violation';
    END IF;

    IF EXISTS (
        SELECT 1 FROM entries where transaction_id = tx_id 
        GROUP BY currency
        HAVING SUM(CASE WHEN direction = 'debit' THEN amount ELSE -amount END) <> 0
    ) THEN
        RAISE EXCEPTION 'Transaction % has unbalanced entries', tx_id
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER check_transaction_balance
AFTER INSERT OR UPDATE ON transactions
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION check_transaction_balance();


CREATE CONSTRAINT TRIGGER entries_balanced
AFTER INSERT OR UPDATE ON entries
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION check_transaction_balance();


CREATE FUNCTION forbid_ledger_changes() RETURNS TRIGGER
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'Ledger is append only'
        USING ERRCODE = 'restrict_violation';
END;
$$;

CREATE TRIGGER transactions_append_only
    BEFORE UPDATE OR DELETE ON transactions
    FOR EACH ROW EXECUTE FUNCTION forbid_ledger_changes();

CREATE TRIGGER entries_append_only
    BEFORE UPDATE OR DELETE ON entries
    FOR EACH ROW EXECUTE FUNCTION forbid_ledger_changes();

-- A view that shows the balance of each account in each currency.
CREATE VIEW accounts_balances AS
-- Add amount when the direction matches the normal balance, subtract when it doesn't.
SELECT
    a.id as account_id,
    a.name,
    a.currency,
    coalesce(sum(
        CASE WHEN e.direction = a.normal_balance THEN e.amount ELSE -e.amount END
    ), 0)::bigint as balance
FROM accounts a
LEFT JOIN entries e ON e.account_id = a.id
GROUP BY a.id;