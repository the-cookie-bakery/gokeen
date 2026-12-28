# Asset and level generators

Run generators through the single entry point:

```sh
python3 tools/generate.py PACK TYPE [TARGET ...] [--all] [--list]
```

Each top-level pack folder owns exactly one raw asset pack:

- `common/` writes `assets/common/`;
- `arena/` owns `assets/arena/`;
- `keen1/` writes `assets/keen1/` and authors Keen 1 levels under
  `source/levels/data/`.

Public generators are grouped by primary output type, such as
`generate_blocks.py`, `generate_levels.py`, `generate_items.py` and
`generate_props.py`. Files beneath those entry points are private
implementations. Generic Blender helpers live in `lib/blender_kit.py`;
inspection utilities live in `inspect/`.

Pack generators may consume assets from another pack by runtime ID, but must
not import another pack's implementation. Targets must be selected explicitly;
omit target arguments to display usage.
