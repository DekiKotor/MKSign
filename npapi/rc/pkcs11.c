#define UNICODE
#define _UNICODE
#include <windows.h>
#include <stdio.h>
typedef unsigned long CK;
typedef CK (__cdecl *init_fn)(void*);
typedef CK (__cdecl *slots_fn)(unsigned char,CK*,CK*);
int wmain(int argc,wchar_t **argv){
 if(argc!=2||wcslen(argv[1])<4||argv[1][1]!=L':'||argv[1][2]!=L'\\')return 2;
 if(!SetDefaultDllDirectories(LOAD_LIBRARY_SEARCH_SYSTEM32))return 3;
 HMODULE h=LoadLibraryExW(argv[1],NULL,LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|LOAD_LIBRARY_SEARCH_SYSTEM32);
 if(!h){printf("{\"status\":\"load-failed\",\"win32\":%lu}\n",GetLastError());return 4;}
 init_fn init=(init_fn)GetProcAddress(h,"C_Initialize"), finish=(init_fn)GetProcAddress(h,"C_Finalize");
 slots_fn slots=(slots_fn)GetProcAddress(h,"C_GetSlotList");
 if(!init||!finish||!slots){puts("{\"status\":\"missing-exports\"}");return 5;}
 CK r=init(NULL), readers=0,cards=0;
 if(r){printf("{\"status\":\"init-failed\",\"code\":%lu}\n",r);return 6;}
 CK a=slots(0,NULL,&readers),b=slots(1,NULL,&cards),c=finish(NULL);
 printf("{\"status\":\"%s\",\"slots\":%lu,\"slotsWithToken\":%lu,\"signingVerified\":false}\n",a||b||c?"slot-query-failed":"ok",readers,cards);
 FreeLibrary(h);return a||b||c?7:0;
}
