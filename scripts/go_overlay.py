"""Shared Go-overlay helpers for the standalone macOS diagnostics."""
import re


def add_imports(source, paths):
    """Declare probe dependencies explicitly instead of borrowing app imports."""
    missing = [path for path in paths
               if not re.search(r'^\s*(?:\w+\s+)?"' + re.escape(path) + r'"\s*$',
                                source, re.MULTILINE)]
    if missing:
        block = "import (\n" + "".join(f'\t"{path}"\n' for path in missing) + ")\n"
        source, count = re.subn(r'^(package\s+\w+\n)',
                               lambda match: match[1] + "\n" + block,
                               source, count=1, flags=re.MULTILINE)
        if count != 1:
            raise ValueError("Go overlay source has no package declaration")
    return source
