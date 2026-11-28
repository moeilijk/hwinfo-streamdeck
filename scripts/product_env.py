"""Product data for the python scripts and tests, read from scripts/product.env.

PRODUCT is a dict with the keys of that file (PRODUCT_ID, PRODUCT_BIN,
PRODUCT_NAME, PRODUCT_SHORT, PRODUCT_REPO); PLUGIN_DIR is "<PRODUCT_ID>.sdPlugin", relative to
the repository root.

A script that imports this sets sys.dont_write_bytecode first, so no
scripts/__pycache__ ends up in the tree.
"""
import pathlib
import re

PRODUCT = {}
for _line in (pathlib.Path(__file__).parent / "product.env").read_text(encoding="utf-8").splitlines():
    _m = re.match(r'^([A-Z_]+)=(.*)$', _line.strip())
    if _m:
        PRODUCT[_m.group(1)] = re.sub(r'^"(.*)"$', r"\1", _m.group(2))
for _key in ("PRODUCT_ID", "PRODUCT_BIN", "PRODUCT_NAME", "PRODUCT_SHORT", "PRODUCT_REPO"):
    if not PRODUCT.get(_key):
        raise SystemExit(f"scripts/product.env: {_key} is missing")

PLUGIN_DIR = PRODUCT["PRODUCT_ID"] + ".sdPlugin"
