"""MkDocs hook: rewrite links that point outside docs/ to the GitHub repo.

The docs deliberately cross-link to source files, demos, and repo-root
markdown (SUBSET.md, TODO.md) using paths like `../orchestrator/...`. Those
resolve when reading the markdown in the repo, but not on the published site
(MkDocs only renders files under docs/). This hook rewrites every `../`
link to an absolute GitHub URL so the site's links work, while leaving the
source markdown untouched (it stays valid for in-repo reading).
"""

import re

REPO = "https://github.com/olivierdevelops/python-compiler"
BLOB = REPO + "/blob/main/"
TREE = REPO + "/tree/main/"

# [text](../some/path)  — capture the link text and the ../-relative target.
_LINK = re.compile(r"\[([^\]]*)\]\((\.\./[^)\s]*)\)")


def _rewrite(match: "re.Match[str]") -> str:
    text, target = match.group(1), match.group(2)
    path = target[3:]  # strip the leading "../"
    base = TREE if path.endswith("/") else BLOB
    return f"[{text}]({base}{path})"


def on_page_markdown(markdown, page, config, files):
    return _LINK.sub(_rewrite, markdown)
