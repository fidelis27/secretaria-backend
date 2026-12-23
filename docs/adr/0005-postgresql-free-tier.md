# ADR 0005: Migrate the database to PostgreSQL Free

## Status

Accepted.

## Context

Aiven is retiring its free MySQL tier on December 21, 2026. A paid database plan is outside the project budget. Aiven offers a free PostgreSQL tier, but the current backend uses MySQL-specific driver behavior, SQL, and migrations.

## Decision

Move the backend database to PostgreSQL and target Aiven for PostgreSQL Free. The local Compose stack, connection adapter, repositories, migrations, and deployment settings will use PostgreSQL. A full-data migration would require a verified backup and a tested MySQL-to-PostgreSQL conversion.

For the current recovery, the user approved a schema-only transition because Aiven's backup fork is unavailable on the free tier and no local MySQL dump was found. Apply the PostgreSQL migrations to an empty target and recreate required data; do not import historical MySQL records. This does not authorize or mean that a production cutover has already occurred.

## Consequences

- Queries use PostgreSQL parameter syntax and JSON aggregation.
- PostgreSQL migrations retain the existing migration version names to support importing `schema_migrations`, with a new migration to create update-timestamp triggers.
- The application pool is limited to 10 connections to fit within the free service's 20-connection limit.
- The free tier has 1 GB of storage, may be powered off after inactivity, and has no 99.99% SLA.
- Database credentials are configured only in the deployment environment; the Aiven service is provisioned by an account owner.
- Historical MySQL records are not included in the approved schema-only transition and must be recreated if needed.
- Before applying migrations to a production target, verify whether it already contains data and back it up; do not reset an existing database.
