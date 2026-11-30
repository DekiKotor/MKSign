#!/usr/bin/env python3
from pathlib import Path
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED
root = Path(__file__).resolve().parent
with ZipFile(root.parent/'assets'/'app-shell.xpi','w') as z:
    for name in ('install.rdf','bootstrap.js','chrome.manifest', *sorted(str(p.relative_to(root)) for p in (root/'native').glob('*'))):
        i=ZipInfo(name,(2026,1,1,0,0,0));i.compress_type=ZIP_DEFLATED
        z.writestr(i,(root/name).read_bytes())
    i=ZipInfo('native/p15-repair.js',(2026,1,1,0,0,0));i.compress_type=ZIP_DEFLATED
    z.writestr(i,(root.parent/'adapter'/'repair.js').read_bytes())
