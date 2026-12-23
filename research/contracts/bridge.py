"""Minimal bridge to the owner's local Graphify source. No provider or CLI."""
import json
from pathlib import Path
import sys
import types

source = Path(sys.argv[1]).resolve()
sys.path.insert(0, str(source))
import graphify
# The package initializer imports every language, including tree-sitter.
# Load only the dependency-free Markdown modules from the same clone.
pkg = types.ModuleType("graphify.extractors")
pkg.__path__ = [str(source / "graphify" / "extractors")]
sys.modules[pkg.__name__] = pkg
from graphify.extractors.base import set_active_scan_root
from graphify.extractors.markdown import extract_markdown
from graphify.markdown_resolution import resolve_markdown_mentions

root = Path.cwd()
set_active_scan_root(root / ".zazz/specifications")
payload = json.load(sys.stdin)
parts, nodes, edges = [], [], []
ids = {}
for name in payload["Docs"]:
    parsed = extract_markdown(root / name)
    if parsed.get("error") or not parsed.get("nodes"):
        raise ValueError("Markdown extraction failed on " + name)
    parts.append(parsed)
    nodes.extend(parsed["nodes"])
    edges.extend(parsed.get("edges", []))
for index, target in enumerate(payload["Defs"]):
    key = "gotest_" + str(index)
    ids[key] = index
    nodes.append(dict(id=key, label=target["Name"], _callable=True,
                      file_type="code", source_file=str(root / target["Path"]),
                      source_location="L" + str(target["Line"])))
resolve_markdown_mentions(parts, nodes, edges, scan_root=root)
result = []
for edge in edges:
    if edge.get("relation") == "references" and edge["target"] in ids:
        result.append(dict(Doc=str(Path(edge["source_file"]).relative_to(root)),
                           Line=int(edge["source_location"].removeprefix("L")),
                           Index=ids[edge["target"]], Kind=edge["confidence"]))
    elif edge.get("relation") == "references" and edge.get("target_file"):
        dest = Path(edge["target_file"])
        if dest.is_relative_to(root):
            result.append(dict(Doc=str(Path(edge["source_file"]).relative_to(root)),
                               Line=int(edge["source_location"].removeprefix("L")),
                               To=str(dest.relative_to(root)), Kind=edge["confidence"]))
json.dump(result, sys.stdout)
