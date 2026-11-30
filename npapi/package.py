#!/usr/bin/env python3
"""Local assembly of authorized already-extracted browser and JRE directories."""
import argparse, hashlib, json, os, pathlib, shutil, struct, tempfile, zipfile
P=pathlib.Path
LIMIT=1_000_000_000

def arch(p):
    with p.open('rb') as f:
        b=f.read(64)
        if b[:2]==b'MZ':
            f.seek(struct.unpack_from('<I',b,60)[0]); h=f.read(6)
            if h[:4]==b'PE\0\0': return {0x14c:'win32',0x8664:'win64'}.get(struct.unpack_from('<H',h,4)[0])
        if b[:4]==b'\x7fELF' and b[5]==1: return {3:'linux32',62:'linux64'}.get(struct.unpack_from('<H',b,18)[0])
    return None

def files(root):
    root=root.resolve(strict=True)
    for p in sorted(root.rglob('*')):
        if p.is_symlink():
            t=p.resolve(strict=True)
            if not t.is_relative_to(root) or not t.is_file(): raise ValueError(f'unsupported symlink {p}')
        if p.is_dir(): continue
        if not p.is_file(): raise ValueError(f'unsupported file {p}')
        yield p,p.relative_to(root).as_posix()

def build(platform,stub,browser,java,out):
    wanted='win32' if platform=='windows' else 'linux64'
    exe=browser/('palemoon.exe' if platform=='windows' else 'palemoon')
    j=java/'bin'/('java.exe' if platform=='windows' else 'java')
    plugins=[java/'bin/plugin2/npjp2.dll',java/'bin/npjp2.dll'] if platform=='windows' else [java/'lib/amd64/libnpjp2.so']
    plugin=next((p for p in plugins if p.is_file()),None)
    if plugin is None: raise ValueError('NPAPI library absent')
    for p in [stub,exe,j,plugin]:
        if arch(p)!=wanted: raise ValueError(f'architecture mismatch: {p}')
    if (java/'lib/deployment.config').exists(): raise ValueError('JRE contains pre-existing deployment.config; use clean extracted runtime')
    out.parent.mkdir(parents=True,exist_ok=True)
    with tempfile.TemporaryDirectory(dir=out.parent) as td:
        zpath=P(td)/'payload.zip'; tmp=P(td)/'package'; manifest={}; seen=set(); expanded=0
        with zipfile.ZipFile(zpath,'w',zipfile.ZIP_DEFLATED,compresslevel=6) as z:
            for prefix,root in [('browser',browser),('java',java)]:
                for p,rel in files(root):
                    name=prefix+'/'+rel
                    if name.lower() in seen: raise ValueError(f'case collision {name}')
                    seen.add(name.lower()); expanded+=p.stat().st_size
                    if expanded>LIMIT-100_000_000: raise ValueError('uncompressed payload exceeds budget')
                    z.write(p,name)
                    with p.open('rb') as f: manifest[name]=hashlib.file_digest(f,'sha256').hexdigest()
        size=stub.stat().st_size+zpath.stat().st_size+48
        if size+expanded>LIMIT-100_000_000: raise ValueError(f'package plus extracted payload {size+expanded} leaves <100MB')
        with zpath.open('rb') as f: digest=hashlib.file_digest(f,'sha256').digest()
        with tmp.open('wb') as dst:
            for p in [stub,zpath]:
                with p.open('rb') as src: shutil.copyfileobj(src,dst)
            dst.write(b'MKNPAPI1'+struct.pack('<Q',zpath.stat().st_size)+digest)
        tmp.chmod(0o755); os.replace(tmp,out)
        with out.open('rb') as f: packagehash=hashlib.file_digest(f,'sha256').hexdigest()
        report={'platform':platform,'package':out.name,'package_sha256':packagehash,'payload_sha256':digest.hex(),'package_bytes':size,'expanded_bytes':expanded,'base_total_bytes':size+expanded,'input_files':manifest,'plugin':plugin.relative_to(java).as_posix()}
        out.with_name(out.name+'.json').write_text(json.dumps(report,indent=2)+'\n'); print(json.dumps({k:v for k,v in report.items() if k!='input_files'},indent=2))

if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('--platform',choices=['windows','linux'],required=True)
    for k in ['stub','browser','java','out']:p.add_argument('--'+k,type=P,required=True)
    a=p.parse_args();build(a.platform,a.stub,a.browser,a.java,a.out)
