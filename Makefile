.PHONY: generate generate-keen generate-gun generate-font generate-keycards generate-martians generate-vorticons generate-signs test toolchain-test vet build run run-editor check ci assetcheck assetlint levelcheck packcheck lint

REPO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
SOURCE_DIR := $(REPO_ROOT)/source
TOOLCHAIN_DIR := $(REPO_ROOT)/toolchain
RAW_ASSETS := $(REPO_ROOT)/assets
BUILD_DIR := $(REPO_ROOT)/build

generate:
	go generate -C $(SOURCE_DIR) ./assets ./shaders

generate-font:
	python3 $(REPO_ROOT)/tools/fonts/generate_sga.py

generate-signs:
	blender -b --python-exit-code 1 --python $(REPO_ROOT)/tools/blender/generate_showcase_signs.py

.PHONY: generate-spaceship
generate-spaceship:
	blender -b --python-exit-code 1 --python $(REPO_ROOT)/tools/blender/generate_spaceship.py

.PHONY: generate-keen1
generate-keen1:
	blender -b --factory-startup --python-exit-code 1 --python $(REPO_ROOT)/tools/blender/generate_keen1.py -- $(REPO_ROOT)

.PHONY: generate-keen1-levels
generate-keen1-levels:
	python3 -B tools/generate_level01.py
	@for n in 02 03 04 05 06 07 08 09 10; do python3 -B tools/generate_keen1_levels.py $$n || exit 1; done

.PHONY: generate-hazards
generate-hazards:
	blender -b --python-exit-code 1 --python $(REPO_ROOT)/tools/blender/generate_hazards.py -- $(REPO_ROOT)

.PHONY: generate-items
generate-items:
	blender -b --python-exit-code 1 --python $(REPO_ROOT)/tools/blender/generate_items.py -- $(REPO_ROOT)

generate-keen:
	blender -b --python $(REPO_ROOT)/tools/blender/generate_keen.py -- $(REPO_ROOT)

generate-gun:
	blender -b --python $(REPO_ROOT)/tools/blender/generate_gun.py -- $(REPO_ROOT)

generate-martians:
	blender -b --python-exit-code 1 --python $(REPO_ROOT)/tools/blender/generate_enemies.py -- $(REPO_ROOT) martians

generate-vorticons:
	blender -b --python-exit-code 1 --python $(REPO_ROOT)/tools/blender/generate_enemies.py -- $(REPO_ROOT) vorticons

generate-keycards:
	python3 $(REPO_ROOT)/tools/blender/generate_keycards.py

test:
	go test -C $(SOURCE_DIR) ./...
	go test -C $(TOOLCHAIN_DIR) ./...

toolchain-test:
	go test -C $(TOOLCHAIN_DIR) ./...

vet:
	cd $(SOURCE_DIR) && go vet ./...

build:
	mkdir -p $(BUILD_DIR)
	go build -C $(SOURCE_DIR) -o $(BUILD_DIR)/gokeen ./cmds/gokeen
	go build -C $(SOURCE_DIR) -o $(BUILD_DIR)/gokeen-editor ./cmds/gokeen-editor
	go build -C $(SOURCE_DIR) -o $(BUILD_DIR)/gokeen-showcase ./cmds/gokeen-showcase
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-assetconv ./assetconv
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-assetimport ./assetimport
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-assetcheck ./assetcheck
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-levelcheck ./levelcheck

run:
	go run -C $(SOURCE_DIR) ./cmds/gokeen

run-editor:
	go run -C $(SOURCE_DIR) ./cmds/gokeen-editor

assetcheck:
	go run -C $(TOOLCHAIN_DIR) ./assetcheck -pack $(SOURCE_DIR)/assets/pack/gokeen.gkp -levels $(SOURCE_DIR)/levels/data -sources $(SOURCE_DIR)/assets

assetlint:
	go run -C $(TOOLCHAIN_DIR) ./assetimport lint --blender blender $(shell find $(RAW_ASSETS) -name '*.blend' | sort)

levelcheck:
	go run -C $(TOOLCHAIN_DIR) ./levelcheck -pack $(SOURCE_DIR)/assets/pack/gokeen.gkp -levels $(SOURCE_DIR)/levels/data

packcheck:
	@tmp=$$(mktemp -d); \
	go run -C $(TOOLCHAIN_DIR) ./assetconv -pack $$tmp/gokeen.gkp -levels $$tmp/levels -sources $(SOURCE_DIR)/assets -raw $(RAW_ASSETS) -blender blender -report $$tmp/asset-report.json; \
	cmp -s $$tmp/gokeen.gkp $(SOURCE_DIR)/assets/pack/gokeen.gkp || { echo "pack rebuild is not deterministic"; rm -rf $$tmp; exit 1; }; \
	cmp -s $$tmp/asset-report.json $(BUILD_DIR)/asset-report.json || { echo "asset report rebuild is not deterministic"; rm -rf $$tmp; exit 1; }; \
	rm -rf $$tmp
	echo "pack rebuild matches committed pack"

lint:
	cd $(SOURCE_DIR) && gorify .
	cd $(TOOLCHAIN_DIR) && gorify .

check: generate test vet build assetlint assetcheck levelcheck packcheck lint

ci: check
