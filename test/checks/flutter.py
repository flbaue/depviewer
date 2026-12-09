"""Model checks for test/fixture-flutter/, a Flutter app my_app with an android/ folder
(spec/wiki/functional-requirements/FR-069-give-native-platform-modules-of-flutter-apps-useful-names.md).

usage: python3 flutter.py <model.json>
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import Checker  # noqa: E402


def main():
    c = Checker(sys.argv[1])
    modules = [n["n"] for n in c.nodes if n.get("k") == "module"]
    c.check("android (my_app)" in modules, f"no module 'android (my_app)': {modules}")
    c.check("app" not in modules, f"a module named only 'app': {modules}")
    c.check("android/lib (my_app)" in modules, f"no module 'android/lib (my_app)': {modules}")
    c.edge("com.example.my_app.Channel.NAME", "com.example.lib.Codes.PREFIX", "access")
    c.edge("com.example.my_app.MainActivity.name()", "com.example.my_app.Channel.NAME", "access")
    names = [n.get("path", n["n"]) for n in c.nodes]
    c.check(not [p for p in names if "GeneratedPluginRegistrant" in p], "GeneratedPluginRegistrant.java is in the model")
    c.check(not [n for n in c.nodes if n.get("k") == "ext-type" and ("flutter" in n.get("q", "").lower() or "androidx" in n.get("q", ""))],
            "references of GeneratedPluginRegistrant are in the model")
    c.check(c.data.get("errors") == 0, f"errors: {c.data.get('errors')}, expected 0")
    if c.failures:
        print("FAIL flutter:", *c.failures, sep="\n  ")
        sys.exit(1)
    print(f"OK flutter: modules {modules}")


if __name__ == "__main__":
    main()
