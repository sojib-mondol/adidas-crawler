.PHONY: build test crawl crawl-cdp export clean

build:
	go build -o bin/crawler ./cmd/crawler

test:
	go test -v ./...

crawl:
	go run ./cmd/crawler -query "メンズ-ウェア・服" -limit 250 -out output/adidas_men_products.xlsx -cache output/products_cache.json

crawl-cdp:
	go run ./cmd/crawler -cdp-url auto -query "メンズ-ウェア・服" -limit 250 -out output/adidas_men_products.xlsx -cache output/products_cache.json

export:
	go run ./cmd/crawler -from-cache -cache output/products_cache.json -out output/adidas_men_products.xlsx

clean:
	rm -rf bin/
