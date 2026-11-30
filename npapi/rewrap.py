#!/usr/bin/env python3
"""Replace only the launcher of an existing MKNPAPI1 package."""
import argparse, hashlib, json, os, pathlib, struct, tempfile, zipfile
MAGIC = b'MKNPAPI1'
LIMIT = 1_000_000_000

def digest_range(f, n, dst=None):
    h = hashlib.sha256()
    while n:
        b = f.read(min(n, 1024*1024))
        if not b: raise ValueError('truncated payload')
        h.update(b)
        if dst is not None: dst.write(b)
        n -= len(b)
    return h.hexdigest()

def rewrap(old, stub, out, expected):
    if out.exists() or out.with_name(out.name+'.json').exists(): raise FileExistsError(out)
    with stub.open('rb') as s:
        assert s.read(2)==b'MZ'
        s.seek(60); off=struct.unpack('<I',s.read(4))[0];s.seek(off)
        assert s.read(6)==b'PE\0\0\x4c\x01', 'stub is not x86 PE'
    with old.open('rb') as f:
        size=old.stat().st_size
        if size<48: raise ValueError('invalid package')
        f.seek(-48,2); footer=f.read(48)
        if footer[:8]!=MAGIC: raise ValueError('invalid footer')
        n=struct.unpack('<Q',footer[8:16])[0]; start=size-48-n
        if n<=0 or start<=0: raise ValueError('invalid payload length')
        if footer[16:].hex()!=expected: raise ValueError('unexpected payload hash')
        f.seek(start)
        if digest_range(f,n)!=expected: raise ValueError('payload hash mismatch')
        # Python zipfile accepts self-extracting ZIPs with a trailing footer.
        with zipfile.ZipFile(old) as z:
            expanded=sum(i.file_size for i in z.infolist())
            if z.testzip() is not None: raise ValueError('payload CRC failure')
        newsize=stub.stat().st_size+n+48
        if newsize+expanded>=LIMIT: raise ValueError('base storage limit exceeded')
        out.parent.mkdir(parents=True,exist_ok=True)
        with tempfile.TemporaryDirectory(dir=out.parent) as td:
            p=pathlib.Path(td)/'package'
            with p.open('wb') as dst, stub.open('rb') as s:
                import shutil
                shutil.copyfileobj(s,dst)
                f.seek(start)
                if digest_range(f,n,dst)!=expected: raise ValueError('payload changed while copying')
                dst.write(footer)
            if p.stat().st_size!=newsize: raise ValueError('package size mismatch')
            with p.open('rb') as q: sha=hashlib.file_digest(q,'sha256').hexdigest()
            p.chmod(0o755); os.link(p,out)
    report=dict(package=out.name,package_sha256=sha,payload_sha256=expected,package_bytes=newsize,expanded_bytes=expanded,base_total_bytes=newsize+expanded)
    with out.with_name(out.name+'.json').open('x') as m: json.dump(report,m,indent=2);m.write('\n')
    print(json.dumps(report,indent=2))

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--old',type=pathlib.Path,required=True);p.add_argument('--stub',type=pathlib.Path,required=True);p.add_argument('--out',type=pathlib.Path,required=True);p.add_argument('--payload-sha256',required=True);a=p.parse_args();rewrap(a.old,a.stub,a.out,a.payload_sha256)
