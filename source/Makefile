.PHONY: generate generate-keen generate-gun generate-font generate-keycards test toolchain-test vet build run check ci assetcheck assetlint levelcheck packcheck lint

REPO_ROOT := $(shell git rev-parse --show-toplevel)
RAW_ASSETS := $(REPO_ROOT)/assets

generate:
	go generate ./assets ./shaders

generate-font:
	python3 ../tools/fonts/generate_sga.py

generate-keen:
	blender -b --python ../tools/blender/generate_keen.py -- $(REPO_ROOT)

generate-gun:
	blender -b --python ../tools/blender/generate_gun.py -- $(REPO_ROOT)

.PHONY: generate-vorticons generate-martians
generate-martians:
	blender -b --python-exit-code 1 --python ../tools/blender/generate_enemies.py -- $(abspath ..) martians

generate-vorticons:
	blender -b --python-exit-code 1 --python ../tools/blender/generate_enemies.py -- $(REPO_ROOT) vorticons

generate-keycards:
	python3 ../tools/blender/generate_keycards.py

test:
	go test ./...
	go test -C ../toolchain ./...

toolchain-test:
	go test -C ../toolchain ./...

vet:
	go vet ./...

build:
	go build -o build/gokeen ./cmds/gokeen
	go build -o build/gokeen-editor ./cmds/gokeen-editor
	go build -o build/gokeen-showcase ./cmds/gokeen-showcase
	go build -C ../toolchain -o ../source/build/gokeen-assetconv ./assetconv
	go build -C ../toolchain -o ../source/build/gokeen-assetimport ./assetimport
	go build -C ../toolchain -o ../source/build/gokeen-assetcheck ./assetcheck
	go build -C ../toolchain -o ../source/build/gokeen-levelcheck ./levelcheck

run:
	go run ./cmds/gokeen

run-editor:
	go run ./cmds/gokeen-editor

assetcheck:
	go run -C ../toolchain ./assetcheck -pack ../source/assets/pack/gokeen.gkp -levels ../source/levels/data -sources ../source/assets

assetlint:
	go run -C ../toolchain ./assetimport lint --blender blender $(shell find $(RAW_ASSETS) -name '*.blend' | sort)

levelcheck:
	go run -C ../toolchain ./levelcheck -pack ../source/assets/pack/gokeen.gkp -levels ../source/levels/data

packcheck:
	@tmp=$$(mktemp -d); \
	go run -C ../toolchain ./assetconv -pack $$tmp/gokeen.gkp -levels $$tmp/levels -sources ../source/assets -raw ../assets -blender blender -report $$tmp/asset-report.json; \
	cmp -s $$tmp/gokeen.gkp ../source/assets/pack/gokeen.gkp || { echo "pack rebuild is not deterministic"; rm -rf $$tmp; exit 1; }; \
	cmp -s $$tmp/asset-report.json ../source/build/asset-report.json || { echo "asset report rebuild is not deterministic"; rm -rf $$tmp; exit 1; }; \
	rm -rf $$tmp
	echo "pack rebuild matches committed pack"

lint:
	gorify .
	cd ../toolchain && gorify .

check: generate test vet build assetlint assetcheck levelcheck packcheck lint

ci: check
