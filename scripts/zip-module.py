"""Package Android module files with Unix permissions on every build host."""

import stat
import sys
import zipfile
from pathlib import Path

root, output = map(Path, sys.argv[1:])
executables = {
    'bin/wadbd-relay', 'system/bin/wadbd', 'service.sh',
    'META-INF/com/google/android/update-binary',
}
with zipfile.ZipFile(output, 'w', compression=zipfile.ZIP_DEFLATED) as archive:
    for file in sorted(root.rglob('*')):
        if not file.is_file():
            continue
        name = file.relative_to(root).as_posix()
        info = zipfile.ZipInfo(name)
        info.create_system = 3
        info.external_attr = (stat.S_IFREG | (0o755 if name in executables else 0o644)) << 16
        archive.writestr(info, file.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
