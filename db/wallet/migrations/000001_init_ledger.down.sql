DROP VIEW IF EXISTS accounts_balances;

DROP TABLE IF EXISTS entries;

DROP TABLE IF EXISTS transactions;

DROP TABLE IF EXISTS accounts;

DROP FUNCTION IF EXISTS check_transaction_balance();

DROP FUNCTION IF EXISTS forbid_ledger_changes();

DROP TYPE IF EXISTS entry_direction;