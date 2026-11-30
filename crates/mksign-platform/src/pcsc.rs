use serde::Serialize;
use std::ffi::{CStr, c_char, c_void};
use std::ptr;

#[cfg(windows)]
type Word = u32;
#[cfg(windows)]
type Status = i32;
#[cfg(windows)]
type Context = usize;
#[cfg(target_os = "linux")]
type Word = std::ffi::c_ulong;
#[cfg(target_os = "linux")]
type Status = std::ffi::c_long;
#[cfg(target_os = "linux")]
type Context = Status;

#[cfg(windows)]
const LIBRARY: &str = "winscard.dll";
#[cfg(target_os = "linux")]
const LIBRARY: &str = "libpcsclite.so.1";
#[cfg(windows)]
const LIST: &[u8] = b"SCardListReadersA\0";
#[cfg(target_os = "linux")]
const LIST: &[u8] = b"SCardListReaders\0";
#[cfg(windows)]
const CHANGE: &[u8] = b"SCardGetStatusChangeA\0";
#[cfg(target_os = "linux")]
const CHANGE: &[u8] = b"SCardGetStatusChange\0";
#[cfg(windows)]
const ATR_BYTES: usize = 36;
#[cfg(target_os = "linux")]
const ATR_BYTES: usize = 33;
const PRESENT: Word = 0x20;

#[repr(C)]
struct ReaderState {
    reader: *const c_char,
    user_data: *mut c_void,
    current: Word,
    event: Word,
    atr_len: Word,
    atr: [u8; ATR_BYTES],
}

#[derive(Debug, Serialize)]
pub struct Reader {
    pub index: usize,
    pub card_present: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub atr: Option<String>,
}

#[derive(Debug, Serialize)]
pub struct CardProbe {
    pub status: &'static str,
    pub readers: Vec<Reader>,
}

impl CardProbe {
    fn status(status: &'static str) -> Self {
        Self {
            status,
            readers: Vec::new(),
        }
    }
}

type Release = unsafe extern "system" fn(Context) -> Status;
struct ScopedContext(Context, Release);
impl Drop for ScopedContext {
    fn drop(&mut self) {
        // The native library remains loaded for the lifetime of the context.
        unsafe { (self.1)(self.0) };
    }
}

fn status_code(status: Status) -> &'static str {
    match status as u32 {
        0x8010_002e => "NO_READERS",
        0x8010_001d | 0x8010_001e => "SERVICE_UNAVAILABLE",
        _ => "PCSC_ERROR",
    }
}

fn load_library() -> Result<libloading::Library, libloading::Error> {
    #[cfg(windows)]
    {
        // LOAD_LIBRARY_SEARCH_SYSTEM32 avoids DLL lookup through the working directory.
        unsafe { libloading::os::windows::Library::load_with_flags(LIBRARY, 0x800) }.map(Into::into)
    }
    #[cfg(target_os = "linux")]
    {
        // Resolve the standard OS PC/SC ABI via the native loader.
        unsafe { libloading::Library::new(LIBRARY) }
    }
}

pub fn probe_readers() -> CardProbe {
    let Ok(library) = load_library() else {
        return CardProbe::status("LIBRARY_UNAVAILABLE");
    };
    // All symbols use the corresponding Windows or pcsc-lite native ABI.
    unsafe {
        let Ok(establish) = library.get::<unsafe extern "system" fn(
            Word,
            *const c_void,
            *const c_void,
            *mut Context,
        ) -> Status>(b"SCardEstablishContext\0") else {
            return CardProbe::status("ABI_UNAVAILABLE");
        };
        let Ok(release) = library.get::<Release>(b"SCardReleaseContext\0") else {
            return CardProbe::status("ABI_UNAVAILABLE");
        };
        let Ok(list) = library.get::<unsafe extern "system" fn(
            Context,
            *const c_char,
            *mut c_char,
            *mut Word,
        ) -> Status>(LIST) else {
            return CardProbe::status("ABI_UNAVAILABLE");
        };
        let Ok(change) =
            library
                .get::<unsafe extern "system" fn(Context, Word, *mut ReaderState, Word) -> Status>(
                    CHANGE,
                )
        else {
            return CardProbe::status("ABI_UNAVAILABLE");
        };
        let mut raw = 0;
        let status = establish(0, ptr::null(), ptr::null(), &mut raw);
        if status != 0 {
            return CardProbe::status(status_code(status));
        }
        let context = ScopedContext(raw, *release);
        let mut length = 0;
        let status = list(context.0, ptr::null(), ptr::null_mut(), &mut length);
        if status != 0 {
            return CardProbe::status(status_code(status));
        }
        if length == 0 {
            return CardProbe::status("NO_READERS");
        }
        if length > 65_536 {
            return CardProbe::status("INVALID_READER_LIST");
        }
        let mut names = vec![0u8; length as usize];
        let status = list(
            context.0,
            ptr::null(),
            names.as_mut_ptr().cast(),
            &mut length,
        );
        if status != 0 {
            return CardProbe::status(status_code(status));
        }
        let Some(mut names) = names.get(..length as usize) else {
            return CardProbe::status("INVALID_READER_LIST");
        };
        let mut states = Vec::new();
        while names.first().is_some_and(|byte| *byte != 0) {
            let Ok(reader) = CStr::from_bytes_until_nul(names) else {
                return CardProbe::status("INVALID_READER_LIST");
            };
            states.push(ReaderState {
                reader: reader.as_ptr(),
                user_data: ptr::null_mut(),
                current: 0,
                event: 0,
                atr_len: 0,
                atr: [0; ATR_BYTES],
            });
            names = &names[reader.to_bytes_with_nul().len()..];
        }
        if names.is_empty() {
            return CardProbe::status("INVALID_READER_LIST");
        }
        if states.is_empty() {
            return CardProbe::status("NO_READERS");
        }
        let status = change(context.0, 0, states.as_mut_ptr(), states.len() as Word);
        if status != 0 {
            return CardProbe::status(status_code(status));
        }
        CardProbe {
            status: "AVAILABLE",
            readers: states
                .iter()
                .enumerate()
                .map(|(index, state)| {
                    let card_present = state.event & PRESENT != 0;
                    let atr = state
                        .atr
                        .get(..state.atr_len as usize)
                        .filter(|bytes| card_present && !bytes.is_empty())
                        .map(|bytes| bytes.iter().map(|byte| format!("{byte:02X}")).collect());
                    Reader {
                        index,
                        card_present,
                        atr,
                    }
                })
                .collect(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn native_statuses_are_normalized() {
        assert_eq!(status_code(0x8010_002eu32 as Status), "NO_READERS");
        assert_eq!(status_code(0x8010_001du32 as Status), "SERVICE_UNAVAILABLE");
    }
}
