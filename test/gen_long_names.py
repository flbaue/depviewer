"""Add a class with long names to a copy of test/fixture (spec/wiki/functional-requirements/FR-133-show-a-plain-tree-with-captioned-arcs.md).

Usage: python3 -I test/gen_long_names.py build/long-names/fixture

The file name has 77 characters and the signature of its method, as the viewer shows it, 90.
"""
import pathlib
import sys

PARAMS = "Order, PriceCalculator, String"
cls = "Order" + "ReconciliationAndSettlement" * 2 + "ServiceImpl"
cls += "X" * (77 - len(cls) - len(".java"))
method = "reconcileOutstandingOrdersAndSettle"
method += "Y" * (90 - len(method) - len(PARAMS) - 2)
assert len(cls + ".java") == 77 and len(f"{method}({PARAMS})") == 90

folder = pathlib.Path(sys.argv[1], "src/main/java/com/example/service")
(folder / f"{cls}.java").write_text(f"""package com.example.service;

import com.example.domain.Order;

public class {cls} {{
    public double {method}(Order order, PriceCalculator prices, String note) {{
        return prices.gross(order.total());
    }}
}}
""", encoding="utf-8")
