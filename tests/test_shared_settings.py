"""The plugin and the desktop window write the same config.json."""
import ast
import json
import os
import tempfile
import unittest
from pathlib import Path


class SettingsManager:  # as in Decky Loader
    def __init__(self, path):
        self.path, self.settings = path, {}

    def read(self):
        with open(self.path, encoding="utf-8") as f:
            self.settings = json.load(f)

    def getSetting(self, key, default=None):
        return self.settings.get(key, default)

    def setSetting(self, key, value):
        self.settings[key] = value
        self.commit()


def shared_settings():
    # main.py needs a running Decky, so only the class is taken from it.
    tree = ast.parse((Path(__file__).parent.parent / "main.py").read_text())
    cls = next(n for n in tree.body if isinstance(n, ast.ClassDef) and n.name == "SharedSettings")
    scope = {"SettingsManager": SettingsManager, "json": json, "os": os}
    exec(compile(ast.Module([cls], []), "main.py", "exec"), scope)
    return scope["SharedSettings"]


class Test(unittest.TestCase):
    def test_changes_made_in_the_window_survive(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d, "config.json")
            path.write_text('{"mode": "rule"}')
            settings = shared_settings()(str(path))
            self.assertEqual(settings.getSetting("mode"), "rule")
            path.write_text('{"mode": "global", "subscriptions": {"home": "https://example.org"}}')
            self.assertEqual(settings.getSetting("mode"), "global")
            settings.setSetting("autostart", True)
            self.assertEqual(json.loads(path.read_text()), {
                "mode": "global", "subscriptions": {"home": "https://example.org"}, "autostart": True})


if __name__ == "__main__":
    unittest.main()
