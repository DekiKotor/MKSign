#define _WIN32_WINNT 0x0601
#include <windows.h>
#include <fwpmu.h>
#include <lm.h>
#include <sddl.h>
#include <objbase.h>
#include <stdio.h>
#include <string.h>
#include <wchar.h>

/* SDK constants absent from this MinGW header version. */
static const GUID layers[] = {
 {0xc38d57d1,0x05a7,0x4c33,{0x90,0x4f,0x7f,0xbc,0xee,0xe6,0x0e,0x82}},
 {0x4a72393b,0x319f,0x44bc,{0x84,0xc3,0xba,0x54,0xdc,0xb3,0xb6,0xb4}}
};
static const GUID user_key =
 {0xaf043a0a,0xb34d,0x4f86,{0x97,0x9c,0xc9,0x03,0x71,0xaf,0x6e,0x66}};
enum { persistent = 1 };
static wchar_t label[] = L"Local user connect containment";
static BYTE marker[] = "LocalUserConnectContainment-v1";

static BOOL same(const GUID *a, const GUID *b) {
 return memcmp(a,b,sizeof(*a)) == 0;
}
static BOOL ours(FWP_BYTE_BLOB blob) {
 return blob.size == sizeof(marker) && blob.data &&
   memcmp(blob.data,marker,sizeof(marker)) == 0;
}
static DWORD lookup_sd(const wchar_t *name, PSECURITY_DESCRIPTOR *sd, ULONG *size) {
 USER_INFO_23 *u = NULL;
 DWORD e = NetUserGetInfo(NULL,name,23,(LPBYTE *)&u);
 if (e) return e;
 wchar_t local[MAX_COMPUTERNAME_LENGTH+1], account[256], domain[256], sddl[256];
 DWORD l=ARRAYSIZE(local), a=ARRAYSIZE(account), d=ARRAYSIZE(domain);
 SID_NAME_USE use;
 LPWSTR sid = NULL;
 if (!(u->usri23_flags & UF_NORMAL_ACCOUNT) || !IsValidSid(u->usri23_user_sid))
   e=ERROR_INVALID_SID;
 else if (!GetComputerNameW(local,&l) ||
          !LookupAccountSidW(NULL,u->usri23_user_sid,account,&a,domain,&d,&use))
   e=GetLastError();
 else if (use != SidTypeUser || _wcsicmp(local,domain))
   e=ERROR_INVALID_ACCOUNT_NAME;
 else if (!ConvertSidToStringSidW(u->usri23_user_sid,&sid))
   e=GetLastError();
 else if (swprintf(sddl,ARRAYSIZE(sddl),L"D:(A;;0x1;;;%ls)",sid)<0)
   e=ERROR_INSUFFICIENT_BUFFER;
 else if (!ConvertStringSecurityDescriptorToSecurityDescriptorW(sddl,SDDL_REVISION_1,sd,size))
   e=GetLastError();
 if (sid) LocalFree(sid);
 NetApiBufferFree(u);
 return e;
}
static DWORD install(HANDLE h, GUID root, GUID keys[2], FWP_BYTE_BLOB sd) {
 FWPM_SUBLAYER0 s = {0};
 s.subLayerKey=root;
 s.displayData.name=label;
 s.flags=persistent;
 s.providerData=(FWP_BYTE_BLOB){sizeof(marker),marker};
 s.weight=0xffff;
 DWORD e=FwpmSubLayerAdd0(h,&s,NULL);
 if (e) return e;
 FWPM_FILTER_CONDITION0 c={0};
 c.fieldKey=user_key;
 c.matchType=FWP_MATCH_EQUAL;
 c.conditionValue.type=FWP_SECURITY_DESCRIPTOR_TYPE;
 c.conditionValue.sd=&sd;
 for (unsigned i=0;i<2;i++) {
   FWPM_FILTER0 f={0};
   f.filterKey=keys[i];
   f.displayData.name=label;
   f.flags=persistent;
   f.providerData=s.providerData;
   f.layerKey=layers[i];
   f.subLayerKey=root;
   f.weight.type=FWP_EMPTY;
   f.action.type=FWP_ACTION_BLOCK;
   f.numFilterConditions=1;
   f.filterCondition=&c;
   e=FwpmFilterAdd0(h,&f,NULL,NULL);
   if (e) return e;
 }
 return ERROR_SUCCESS;
}
static DWORD remove_owned(HANDLE h, GUID root, GUID keys[2]) {
 FWPM_SUBLAYER0 *s=NULL;
 DWORD e=FwpmSubLayerGetByKey0(h,&root,&s);
 BOOL exists=(e==0);
 if (e && e!=(DWORD)FWP_E_SUBLAYER_NOT_FOUND) return e;
 if (s) {
   BOOL ok=ours(s->providerData) && !s->providerKey;
   FwpmFreeMemory0((void **)&s);
   if (!ok) return ERROR_INVALID_DATA;
 }
 for (unsigned i=0;i<2;i++) {
   FWPM_FILTER0 *f=NULL;
   e=FwpmFilterGetByKey0(h,&keys[i],&f);
   if (e==(DWORD)FWP_E_FILTER_NOT_FOUND) continue;
   if (e) return e;
   BOOL ok=exists && ours(f->providerData) && !f->providerKey &&
           same(&f->layerKey,&layers[i]) && same(&f->subLayerKey,&root) &&
           f->action.type==FWP_ACTION_BLOCK && f->numFilterConditions==1 &&
           same(&f->filterCondition[0].fieldKey,&user_key);
   FwpmFreeMemory0((void **)&f);
   if (!ok) return ERROR_INVALID_DATA;
   e=FwpmFilterDeleteByKey0(h,&keys[i]);
   if (e) return e;
 }
 return exists ? FwpmSubLayerDeleteByKey0(h,&root) : ERROR_SUCCESS;
}
int wmain(int argc, wchar_t **argv) {
 GUID root, zero={0};
 wchar_t canonical[40];
 if (argc==2 && !wcscmp(argv[1],L"new-id")) {
   if (FAILED(CoCreateGuid(&root)) || !StringFromGUID2(&root,canonical,ARRAYSIZE(canonical)))
     return 1;
   return wprintf(L"%ls\n",canonical)<0;
 }
 BOOL add=argc==4 && !wcscmp(argv[1],L"install");
 BOOL del=argc==3 && !wcscmp(argv[1],L"rollback");
 if ((!add && !del) || wcslen(argv[2])!=38 || argv[2][0]!=L'{' ||
     FAILED(CLSIDFromString(argv[2],&root)) || same(&root,&zero) ||
     !StringFromGUID2(&root,canonical,ARRAYSIZE(canonical)) ||
     _wcsicmp(canonical,argv[2])) {
   fwprintf(stderr,L"Usage: wfp-user new-id | install {id} local-user | rollback {id}\n");
   return 2;
 }
 GUID keys[2]={root,root};
 keys[0].Data1 ^= 0x5176cf91u;
 keys[1].Data1 ^= 0x4f9b3262u;
 PSECURITY_DESCRIPTOR sd=NULL;
 ULONG n=0;
 HANDLE h=NULL;
 DWORD e=0;
 const wchar_t *phase=L"local account / SID";
 if (add && (e=lookup_sd(argv[3],&sd,&n))) goto done;
 phase=L"FwpmEngineOpen0";
 if ((e=FwpmEngineOpen0(NULL,RPC_C_AUTHN_WINNT,NULL,NULL,&h))) goto done;
 phase=L"FwpmTransactionBegin0";
 if ((e=FwpmTransactionBegin0(h,0))) goto done;
 phase=add ? L"install objects" : L"verify/delete owned objects";
 e=add ? install(h,root,keys,(FWP_BYTE_BLOB){n,(BYTE *)sd}) :
         remove_owned(h,root,keys);
 if (!e) {
   phase=L"FwpmTransactionCommit0";
   e=FwpmTransactionCommit0(h);
 }
 if (e) FwpmTransactionAbort0(h);
done:
 if (h) FwpmEngineClose0(h);
 if (sd) LocalFree(sd);
 if (e) {
   fwprintf(stderr,L"%ls failed: 0x%08lx\n",phase,(unsigned long)e);
   return 1;
 }
 wprintf(L"%ls committed for %ls\n",argv[1],canonical);
 return 0;
}
