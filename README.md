# IPLOC

This is a HTTP service to translate an ip(`v4`/`v6`) to a country code.

## How to work

It is using `ipinfo` API to do the job. then cache the result into local `leveldb` to eliminate the API query frequency.

## How to use

build from source:
```shell
git clone
go mod tidy
make iplocd

# 
cp iploc.toml.sample iploc.toml
./iplocd
```

There're 3 endpoints.

- `http://localhost:3003/geo/8.8.8.8` to get `geo country code` of ip address `8.8.8.8`
- `http://localhost:3003/geo` to get `geo country code` of current remote ip
- `http://localhost:3003/reload` to reload local config from `iploc.toml` after some modifications

## Bonus

In the directory `cmd/randtest`, it is a pure testing for some kinds of random algo.
