#include <windows.h>
__declspec(dllexport) unsigned long C_Initialize(void *p){return p?7:0;}
__declspec(dllexport) unsigned long C_Finalize(void *p){return p?7:0;}
__declspec(dllexport) unsigned long C_GetSlotList(unsigned char present,unsigned long *slots,unsigned long *n){if(!n||slots)return 7;*n=present?1:2;return 0;}
