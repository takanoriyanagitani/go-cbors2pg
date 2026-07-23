#!/bin/bash

export COPY_TARGET_SCHEMA_TABLE="public,test4cbors2pg"

export PGDATABASE=tdb4cbors2pg

export TARGET_COLUMN_NAMES="devid,subid,dtime,vals1,vals2,vals3"

export PGUSER=postgres

export PGPORT=54327
export PGHOST=127.0.0.1

export CONV_INFO="dtime=unixtime_us2time"

reals1(){
	(
		printf 8f # an array w/ 15 items
		printf fa00000000 # 0.0, float32
		printf fa3f000000 # 0.5, float32
		printf fa3f800000 # 1.0, float32
		printf fa3fc00000 # 1.5, float32
		printf fa40000000 # 2.0, float32
		printf fa40200000 # 2.5, float32
		printf fa40400000 # 3.0, float32
		printf fa40600000 # 3.5, float32
		printf fa40800000 # 4.0, float32
		printf fa40900000 # 4.5, float32
		printf fa40a00000 # 5.0, float32
		printf fa40b00000 # 5.5, float32
		printf fa40c00000 # 6.0, float32
		printf fa40d00000 # 6.5, float32
		printf fa40e00000 # 7.0, float32
	) |
		xxd -r -ps
}

input1(){
	printf 86 | xxd -r -ps # an array w/ 6 items

	printf 50cafef00ddeadbeefface864299792458 | xxd -r -ps # UUID
	printf 17 | xxd -r -ps # int64
	printf 1b000656b4bb1e7f40 | xxd -r -ps # unixtime in us
	reals1
	reals1
	reals1
}

input2(){
	input1
	input1
}

input4(){
	input2
	input2
}

input8(){
	input4
	input4
}

input16(){
	input8
	input8
}

input128(){
	input16
	input16
	input16
	input16
	input16
	input16
	input16
	input16
}

input128 |
	./cmd/cbors2pg/cbors2pg
