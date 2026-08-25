#!/usr/bin/env python3
"""Migrador de datos MySQL -> PostgreSQL (BD fin).

Uso en VPS (despues de aplicar migrations/000001_init.up.sql):
    MYSQL_PASSWORD='...' python3 deploy/migrate-mysql-to-pg.py

Variables opcionales: MYSQL_CONTAINER (def: finai-db), PG_CONTAINER (def: finai-pg),
MYSQL_USER (def: root), PG_USER (def: postgres), PG_DB (def: fin).
"""
import os
import re
import subprocess
import sys

MYSQL_C = os.environ.get('MYSQL_CONTAINER', 'finai-db')
PG_C = os.environ.get('PG_CONTAINER', 'finai-pg')
MYSQL_USER = os.environ.get('MYSQL_USER', 'root')
PG_USER = os.environ.get('PG_USER', 'postgres')
PG_DB = os.environ.get('PG_DB', 'fin')
MYSQL_PASS = os.environ.get('MYSQL_PASSWORD')

if not MYSQL_PASS:
    sys.exit('ERROR: exporta MYSQL_PASSWORD antes de ejecutar')

MYSQL = ['docker', 'exec', '-e', f'MYSQL_PWD={MYSQL_PASS}', MYSQL_C,
         'mysql', '-B', '-N', '-u', MYSQL_USER, 'fin']
PSQL = ['docker', 'exec', '-i', PG_C, 'psql', '-U', PG_USER, '-d', PG_DB,
        '-q', '-v', 'ON_ERROR_STOP=1']


def run(cmd, input_bytes=None):
    r = subprocess.run(cmd, input=input_bytes, capture_output=True)
    return r.returncode, r.stdout, r.stderr


# 1) Columnas por tabla desde PG (orden identico al baseline)
rc, out, err = run(['docker', 'exec', PG_C, 'psql', '-U', PG_USER, '-d', PG_DB, '-tAc',
                    "SELECT t.table_name, string_agg(c.column_name, ',' ORDER BY c.ordinal_position) "
                    'FROM information_schema.tables t JOIN information_schema.columns c '
                    'ON c.table_name = t.table_name AND c.table_schema = t.table_schema '
                    "WHERE t.table_schema='public' GROUP BY t.table_name ORDER BY t.table_name"])
assert rc == 0, err.decode()
tables = [(l.split('|')[0], l.split('|')[1]) for l in out.decode().strip().splitlines()]
print(f'Tablas a migrar: {len(tables)}')

ZERO_DATE = re.compile(rb'(^|\t)0000-00-00([ 0-9:]*)(?=\t|$)')

payload = [b'SET session_replication_role = replica;\n']
tbl_names = ', '.join(t[0] for t in tables)
payload.append(f'TRUNCATE {tbl_names} CASCADE;\n'.encode())

for name, cols in tables:
    rc, data, e1 = run(MYSQL + ['-e', f'SELECT {cols} FROM `{name}`'])
    assert rc == 0, f'{name}: {e1.decode()}'
    if not data:
        payload.append(f'COPY {name} ({cols}) FROM STDIN;\n\\.\n'.encode())
        continue
    data = ZERO_DATE.sub(rb'\1\\N\2', data)
    # mysql -B imprime NULL literal; psql COPY espera \N
    data = b'\n'.join(
        b'\t'.join(f if f != b'NULL' else b'\\N' for f in row.split(b'\t'))
        for row in data.split(b'\n'))
    payload.append(f'COPY {name} ({cols}) FROM STDIN;\n'.encode() + data + b'\\.\n')

rc, _, err = run(PSQL, b''.join(payload))
if rc != 0:
    print(err.decode()[:2000])
    sys.exit('ERROR: carga fallo')

# 2) Sincronizar secuencias solo de tablas con identidad en 'id'
rc, out, err = run(['docker', 'exec', PG_C, 'psql', '-U', PG_USER, '-d', PG_DB, '-tAc',
                    "SELECT table_name FROM information_schema.columns "
                    "WHERE table_schema='public' AND column_name='id' AND is_identity='YES'"])
assert rc == 0, err.decode()
seqs = [f"SELECT setval(pg_get_serial_sequence('{t}','id'), "
        f"COALESCE((SELECT MAX(id) FROM {t}), 0) + 1, false);"
        for t in out.decode().split()]
rc, _, err = run(['docker', 'exec', PG_C, 'psql', '-U', PG_USER, '-d', PG_DB, '-q'] +
                 sum([['-c', s] for s in seqs], []))
if rc != 0:
    print(err.decode()[:1000])
    sys.exit('ERROR: sincronizacion de secuencias fallo')
print('Secuencias sincronizadas')

# 3) Validacion conteos MySQL vs PostgreSQL
print(f"{'tabla':24} {'mysql':>7} {'pg':>7}")
diffs = 0
for name, _ in tables:
    _, m, _ = run(MYSQL + ['-e', f'SELECT COUNT(*) FROM `{name}`'])
    _, p, _ = run(['docker', 'exec', PG_C, 'psql', '-U', PG_USER, '-d', PG_DB,
                   '-tAc', f'SELECT COUNT(*) FROM {name}'])
    mc, pc = int(m.decode().strip() or 0), int(p.decode().strip() or 0)
    flag = '' if mc == pc else '  <-- DIFIERE'
    if mc != pc:
        diffs += 1
    print(f'{name:24} {mc:>7} {pc:>7}{flag}')
print('DIFERENCIAS:', diffs)
sys.exit(1 if diffs else 0)
