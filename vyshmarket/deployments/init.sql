CREATE ROLE orders LOGIN PASSWORD 'orders';
CREATE ROLE payments LOGIN PASSWORD 'payments';

CREATE DATABASE orders OWNER orders;
CREATE DATABASE payments OWNER payments;
REVOKE CONNECT ON DATABASE orders, payments FROM PUBLIC;
GRANT CONNECT ON DATABASE orders TO orders;
GRANT CONNECT ON DATABASE payments TO payments;

\connect orders
SET ROLE orders;
\i /migrations/orders.sql
\i /migrations/outbox.sql

\connect payments
SET ROLE payments;
\i /migrations/payments.sql
\i /migrations/outbox.sql
