# Database Backup Guide

## Overview

This guide provides comprehensive procedures for backing up and restoring the GIMS PostgreSQL database. Regular backups are essential for disaster recovery, compliance, and data protection.

## Backup Strategy

### Backup Types

| Type | Frequency | Retention | Use Case |
|------|-----------|-----------|----------|
| **Full Backup** | Daily | 30 days | Complete recovery |
| **Incremental (WAL)** | Continuous | 7 days | Point-in-time recovery |
| **Schema Only** | Weekly | 90 days | Structure recovery |
| **Pre-Deployment** | Per deployment | 180 days | Rollback capability |

### Backup Schedule (Recommended)

```
00:00  - Full backup (pg_dump custom format)
06:00  - Incremental WAL archive check
12:00  - Full backup (alternate)
18:00  - Incremental WAL archive check
```

## Prerequisites

### PostgreSQL Tools
```bash
# Verify tools are installed
pg_dump --version
pg_restore --version
psql --version
```

### Required Permissions
- Database superuser or user with `pg_read_all_data` role
- Write access to backup storage directory
- Network access to database server

### Storage Requirements
- Estimate: 3-5x database size for full backups
- Compress backups (custom format does this automatically)
- Store on separate disk/volume from database
- Off-site replication recommended

## Backup Procedures

### 1. Full Database Backup (Custom Format)

**Recommended for production - includes compression and parallel restore capability**

```bash
# Basic full backup
pg_dump -U postgres -d gims_db -F c -f gims_backup_$(date +%Y%m%d_%H%M%S).dump

# With compression level (0-9, default 6)
pg_dump -U postgres -d gims_db -F c -Z 6 -f gims_backup_$(date +%Y%m%d_%H%M%S).dump

# Parallel dump for large databases (requires PostgreSQL 13+)
pg_dump -U postgres -d gims_db -F c -j 4 -f gims_backup_$(date +%Y%m%d_%H%M%S).dump

# Exclude activity logs (large table, can be recreated)
pg_dump -U postgres -d gims_db -F c --exclude-table=activity_logs -f gims_backup_$(date +%Y%m%d_%H%M%S).dump
```

**Options Explained:**
- `-U postgres` - Connect as postgres user
- `-d gims_db` - Database name
- `-F c` - Custom format (compressed, supports parallel restore)
- `-Z 6` - Compression level (0=none, 9=maximum)
- `-j 4` - Parallel jobs (4 threads)
- `-f` - Output file
- `--exclude-table` - Skip specific tables

### 2. Full Database Backup (Plain SQL Format)

```bash
# Plain SQL backup (human readable, larger)
pg_dump -U postgres -d gims_db -f gims_backup_$(date +%Y%m%d_%H%M%S).sql

# With data only
pg_dump -U postgres -d gims_db --data-only -f gims_data_$(date +%Y%m%d_%H%M%S).sql

# With schema only
pg_dump -U postgres -d gims_db --schema-only -f gims_schema_$(date +%Y%m%d_%H%M%S).sql
```

### 3. Specific Table Backups

```bash
# Backup critical tables only
pg_dump -U postgres -d gims_db -t users -t employees -t departments -t records -F c -f gims_critical_$(date +%Y%m%d_%H%M%S).dump

# Backup with specific schema
pg_dump -U postgres -d gims_db -n public -F c -f gims_public_$(date +%Y%m%d_%H%M%S).dump
```

### 4. Automated Backup Script

Create `/opt/gims/backup.sh`:

```bash
#!/bin/bash
# GIMS Database Backup Script
# Run via cron: 0 0 * * * /opt/gims/backup.sh

set -euo pipefail

# Configuration
DB_USER="postgres"
DB_NAME="gims_db"
BACKUP_DIR="/var/backups/gims"
RETENTION_DAYS=30
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="${BACKUP_DIR}/gims_full_${DATE}.dump"
LOG_FILE="${BACKUP_DIR}/backup_${DATE}.log"

# Create backup directory
mkdir -p "${BACKUP_DIR}"

# Log function
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" | tee -a "${LOG_FILE}"
}

log "Starting GIMS database backup..."

# Perform backup
if pg_dump -U "${DB_USER}" -d "${DB_NAME}" -F c -Z 6 -j 4 -f "${BACKUP_FILE}" 2>>"${LOG_FILE}"; then
    log "Backup completed successfully: ${BACKUP_FILE}"
    
    # Get file size
    SIZE=$(du -h "${BACKUP_FILE}" | cut -f1)
    log "Backup size: ${SIZE}"
    
    # Verify backup
    if pg_restore -l "${BACKUP_FILE}" > /dev/null 2>>"${LOG_FILE}"; then
        log "Backup verification passed"
    else
        log "ERROR: Backup verification failed!"
        exit 1
    fi
else
    log "ERROR: Backup failed!"
    exit 1
fi

# Clean old backups
log "Cleaning backups older than ${RETENTION_DAYS} days..."
find "${BACKUP_DIR}" -name "gims_full_*.dump" -mtime +${RETENTION_DAYS} -delete
find "${BACKUP_DIR}" -name "backup_*.log" -mtime +${RETENTION_DAYS} -delete

log "Backup process completed."
```

Make executable and schedule:
```bash
chmod +x /opt/gims/backup.sh
# Add to crontab
crontab -e
# 0 0 * * * /opt/gims/backup.sh
```

### 5. WAL Archiving (Point-in-Time Recovery)

Configure in `postgresql.conf`:
```conf
wal_level = replica
archive_mode = on
archive_command = 'cp %p /var/lib/postgresql/wal_archive/%f'
max_wal_senders = 3
wal_keep_segments = 64
```

Restore WAL archive:
```bash
# Restore to specific timestamp
pg_restore -U postgres -d gims_restore --recovery-target-time="2024-01-15 10:30:00" /var/lib/postgresql/wal_archive/
```

## Restoration Procedures

### 1. Restore Full Backup (Custom Format)

**Create new database and restore:**
```bash
# 1. Create empty database
createdb -U postgres gims_restore_test

# 2. Restore (verbose)
pg_restore -U postgres -d gims_restore_test -v gims_backup_20240115_000000.dump

# 3. Restore with parallel jobs (faster)
pg_restore -U postgres -d gims_restore_test -j 4 -v gims_backup_20240115_000000.dump

# 4. Restore specific tables only
pg_restore -U postgres -d gims_restore_test -t users -t employees gims_backup_20240115_000000.dump

# 5. Restore schema only
pg_restore -U postgres -d gims_restore_test --schema-only gims_backup_20240115_000000.dump

# 6. Restore data only
pg_restore -U postgres -d gims_restore_test --data-only gims_backup_20240115_000000.dump
```

### 2. Restore Plain SQL Backup

```bash
# 1. Create database
createdb -U postgres gims_restore_test

# 2. Restore
psql -U postgres -d gims_restore_test -f gims_backup_20240115_000000.sql

# 3. Restore with single transaction (safer)
psql -U postgres -d gims_restore_test --single-transaction -f gims_backup_20240115_000000.sql
```

### 3. Production Restore (Replace Existing Database)

**⚠️ DESTRUCTIVE - Use with extreme caution**

```bash
# 1. Terminate all connections
psql -U postgres -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'gims_db' AND pid <> pg_backend_pid();"

# 2. Drop and recreate database
dropdb -U postgres gims_db
createdb -U postgres gims_db

# 3. Restore
pg_restore -U postgres -d gims_db -j 4 -v gims_backup_20240115_000000.dump

# 4. Run migrations if needed
cd /path/to/backend && go run main.go
```

### 4. Point-in-Time Recovery (PITR)

```bash
# 1. Restore base backup
pg_restore -U postgres -d gims_pitr gims_backup_20240115_000000.dump

# 2. Create recovery signal file
touch /var/lib/postgresql/14/main/recovery.signal

# 3. Configure recovery in postgresql.auto.conf
cat >> /var/lib/postgresql/14/main/postgresql.auto.conf << EOF
restore_command = 'cp /var/lib/postgresql/wal_archive/%f %p'
recovery_target_time = '2024-01-15 10:30:00'
recovery_target_action = 'promote'
EOF

# 4. Start PostgreSQL
systemctl start postgresql

# 5. Verify recovery
psql -U postgres -d gims_pitr -c "SELECT * FROM users ORDER BY created_at DESC LIMIT 5;"
```

## Verification Procedures

### 1. Backup Integrity Check

```bash
# List contents without restoring
pg_restore -l gims_backup_20240115_000000.dump

# Check specific table
pg_restore -l gims_backup_20240115_000000.dump | grep users
```

### 2. Test Restore to Staging

```bash
#!/bin/bash
# test_restore.sh - Run weekly to verify backups

DATE=$(date +%Y%m%d)
LATEST_BACKUP=$(ls -t /var/backups/gims/gims_full_*.dump | head -1)

if [ -z "$LATEST_BACKUP" ]; then
    echo "No backup found!"
    exit 1
fi

echo "Testing restore of: $LATEST_BACKUP"

# Restore to test database
createdb -U postgres gims_test_${DATE}
pg_restore -U postgres -d gims_test_${DATE} -v "$LATEST_BACKUP" 2>&1 | tail -20

# Verify row counts
psql -U postgres -d gims_test_${DATE} -c "
SELECT 
    'users' as table_name, count(*) as rows FROM users
UNION ALL SELECT 'employees', count(*) FROM employees
UNION ALL SELECT 'departments', count(*) FROM departments
UNION ALL SELECT 'records', count(*) FROM records;
"

# Cleanup
dropdb -U postgres gims_test_${DATE}

echo "Test restore completed successfully"
```

### 3. Checksum Verification

```bash
# Generate checksums
sha256sum gims_backup_20240115_000000.dump > gims_backup_20240115_000000.dump.sha256

# Verify later
sha256sum -c gims_backup_20240115_000000.dump.sha256
```

## Backup Storage & Security

### Storage Locations

| Tier | Location | Retention | Access |
|------|----------|-----------|--------|
| **Primary** | Local backup server | 30 days | Immediate |
| **Secondary** | Off-site (S3/NAS) | 90 days | Within hours |
| **Archive** | Cold storage (Glacier) | 7 years | Days |

### Encryption

**At-rest encryption for backup files:**
```bash
# Encrypt backup
gpg --cipher-algo AES256 --compress-algo 1 --symmetric gims_backup_20240115_000000.dump

# Decrypt for restore
gpg --decrypt gims_backup_20240115_000000.dump.gpg | pg_restore -U postgres -d gims_restore
```

### Access Control
- Backup files: `600` permissions, owned by postgres user
- Backup directory: `700` permissions
- Encryption keys: Stored in secure key management system (HashiCorp Vault, AWS KMS)

## Disaster Recovery Plan

### RTO/RPO Targets

| Metric | Target |
|--------|--------|
| **RPO** (Recovery Point Objective) | 1 hour (WAL archiving) |
| **RTO** (Recovery Time Objective) | 2 hours (full restore) |
| **RTO** (Critical tables only) | 30 minutes |

### Recovery Scenarios

#### Scenario 1: Accidental Table Drop
```bash
# Restore single table
pg_restore -U postgres -d gims_db -t employees gims_backup_latest.dump
```

#### Scenario 2: Data Corruption
```bash
# Full restore from last clean backup
# 1. Identify corruption time
# 2. Restore backup from before corruption
# 3. Apply WAL up to corruption point
```

#### Scenario 3: Complete Server Loss
```bash
# 1. Provision new PostgreSQL server
# 2. Restore latest full backup
# 3. Apply WAL archive
# 4. Update application config
# 5. Verify application connectivity
```

#### Scenario 4: Ransomware/Encryption
```bash
# 1. Isolate affected systems
# 2. Verify backup integrity (checksums)
# 3. Restore from offline/immutable backup
# 4. Rotate all credentials
# 4. Investigate attack vector
```

## Monitoring & Alerting

### Backup Success Monitoring

```bash
# Add to backup script for alerting
# On failure:
curl -X POST https://alerts.example.com/webhook \
  -H "Content-Type: application/json" \
  -d '{"alert": "GIMS Backup Failed", "server": "db-prod-01", "time": "'$(date -Iseconds)'"}'

# On success:
curl -X POST https://metrics.example.com/push \
  -d "gims_backup_success 1 $(date +%s)"
```

### Key Metrics to Track
- Backup duration (trend)
- Backup size (growth trend)
- Restore test success rate (100% target)
- Time since last successful backup
- WAL archive lag

### Prometheus Metrics (if using)

```yaml
# node_exporter or custom collector
- name: gims_backup_last_success_timestamp
  type: gauge
  help: "Unix timestamp of last successful backup"
- name: gims_backup_duration_seconds
  type: histogram
  help: "Backup duration in seconds"
- name: gims_backup_size_bytes
  type: gauge
  help: "Size of latest backup file"
```

## Development vs Production

### Development
```bash
# Quick backup
pg_dump -U postgres -d gims_db -F c -f dev_backup.dump

# Quick restore
dropdb -U postgres gims_db && createdb -U postgres gims_db
pg_restore -U postgres -d gims_db dev_backup.dump

# Use seed data instead for fresh start
go run main.go  # Auto-migrates and seeds
```

### Production
- Use automated scripts with logging
- Off-site storage mandatory
- Encryption mandatory
- Regular restore testing (monthly minimum)
- Documented runbooks for each scenario
- 24/7 alerting on backup failures

## Troubleshooting

### Common Issues

**"pg_dump: error: connection to database failed"**
- Check PostgreSQL is running: `systemctl status postgresql`
- Verify connection parameters (host, port, user, password)
- Check `pg_hba.conf` allows connection

**"pg_restore: error: could not execute query: ERROR: duplicate key value violates unique constraint"**
- Target database not empty
- Drop and recreate database first
- Or use `--clean --if-exists` flags

**"pg_restore: error: input file appears to be a text format dump"**
- Used `pg_restore` on plain SQL file
- Use `psql -f file.sql` instead

**"Out of memory during restore"**
- Reduce parallel jobs: `-j 2` or `-j 1`
- Increase `work_mem` temporarily
- Restore tables individually

**"Permission denied"**
- Run as postgres user: `sudo -u postgres pg_restore ...`
- Check file permissions on backup file

### Performance Tuning

```bash
# For large databases, tune these during restore:
# In postgresql.conf (temporarily):
maintenance_work_mem = '2GB'
work_mem = '256MB'
max_parallel_maintenance_workers = 8
checkpoint_completion_target = 0.9
wal_buffers = '64MB'

# Reload config
psql -U postgres -c "SELECT pg_reload_conf();"
```

## Compliance & Audit

### Backup Retention Policy

| Data Type | Minimum Retention | Regulation |
|-----------|-------------------|------------|
| Full backups | 30 days | Operational |
| Monthly full | 12 months | Compliance |
| Yearly full | 7 years | Legal/Regulatory |
| WAL archives | 7 days | PITR |
| Schema backups | 90 days | Structure audit |

### Audit Trail

Maintain backup log:
```
Date,Type,File,Size,Duration,Status,Checksum,Verified
2024-01-15,Full,gims_full_20240115_000000.dump,245MB,180s,Success,abc123...,Yes
```

### Compliance Checks
- [ ] Backups encrypted at rest
- [ ] Backups stored in separate geographic region
- [ ] Restore tested quarterly
- [ ] Access to backups logged and monitored
- [ ] Retention policy enforced automatically
- [ ] Recovery procedures documented and current

## Quick Reference Card

```bash
# ========== BACKUP ==========
# Full backup (production)
pg_dump -U postgres -d gims_db -F c -Z 6 -j 4 -f backup.dump

# Schema only
pg_dump -U postgres -d gims_db --schema-only -f schema.sql

# Data only
pg_dump -U postgres -d gims_db --data-only -f data.sql

# ========== RESTORE ==========
# Create DB + restore
createdb -U postgres new_db && pg_restore -U postgres -d new_db -j 4 backup.dump

# Restore single table
pg_restore -U postgres -d gims_db -t users backup.dump

# Plain SQL restore
psql -U postgres -d new_db -f backup.sql

# ========== VERIFY ==========
# List contents
pg_restore -l backup.dump

# Test restore
createdb -U postgres test_db && pg_restore -U postgres -d test_db backup.dump

# ========== MAINTENANCE ==========
# Clean old backups (30 days)
find /backups -name "*.dump" -mtime +30 -delete

# Check backup size
du -h /backups/gims_backup_latest.dump
```

## Contact & Escalation

| Issue | Contact | SLA |
|-------|---------|-----|
| Backup failure | DBA Team | 1 hour |
| Restore request | DBA Team | 2 hours |
| Disaster recovery | IT Management | Immediate |
| Compliance audit | Security Team | 24 hours |

---

**Document Version:** 1.0  
**Last Updated:** 2024-01-15  
**Next Review:** 2024-04-15