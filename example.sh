#!/bin/bash

bin="./cmd/pgrows2rawbytes2cbors/pgrows2rawbytes2cbors"

export ENV_QUERY_SIZE_MAX=1048576

export PGUSER=postgres
export PGHOST=127.0.0.1
export PGPORT=54831

export PGDATABASE=postgres

echo "
	SELECT 1::SMALLINT, 2::BIGINT, 0.0::REAL, TO_TIMESTAMP(0), 'HELO'::BYTEA
	UNION ALL
	SELECT 3::SMALLINT, 4::BIGINT, 0.5::REAL, TO_TIMESTAMP(1), 'WRLD'::BYTEA
	UNION ALL
	SELECT 6::SMALLINT, 7::BIGINT, 1.0::REAL, TO_TIMESTAMP(2), 'WWWW'::BYTEA
" |
	"${bin}" |
	python3 -m cbor2.tool --pretty --sequence |
	jq -c
