import java.io.File;
import java.io.InputStream;
import java.nio.file.Files;
import java.security.MessageDigest;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;

/** Read-only slot enumeration in a fresh Java 8 process. No login or signing. */
public final class MKSignTokenProbe {
    public static void main(String[] args) {
        if (args.length != 2 || !args[1].matches("[a-fA-F0-9]{64}")) { System.err.println("Usage: MKSignTokenProbe <absolute DLL path> <sha256>"); System.exit(2); }
        System.out.println("JAVA=" + System.getProperty("java.version") + " ARCH=" + System.getProperty("sun.arch.data.model"));
        if (!"32".equals(System.getProperty("sun.arch.data.model")) || !"1.8.0_291".equals(System.getProperty("java.version"))) {
            System.err.println("REFUSED: expected bundled Java 8u291 x86"); System.exit(2);
        }
        File library = new File(args[0]);
        if (!library.isAbsolute() || !library.isFile()) { System.err.println("REFUSED: missing absolute library path"); System.exit(2); }
        try {
            String path = library.getCanonicalPath();
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            try (InputStream in = Files.newInputStream(new File(path).toPath())) {
                byte[] buffer = new byte[32768];
                for (int n; (n=in.read(buffer)) != -1;) digest.update(buffer,0,n);
            }
            StringBuilder hex = new StringBuilder();
            for (byte b : digest.digest()) hex.append(String.format("%02x", b & 255));
            if (!hex.toString().equalsIgnoreCase(args[1])) {
                System.err.println("REFUSED: library identity changed"); System.exit(2);
            }
            System.out.println("LIBRARY=" + path);
            Class<?> wrapper = Class.forName("sun.security.pkcs11.wrapper.PKCS11");
            Class<?> init = Class.forName("sun.security.pkcs11.wrapper.CK_C_INITIALIZE_ARGS");
            Method get = wrapper.getMethod("getInstance", String.class, String.class, init, boolean.class);
            Object p11 = get.invoke(null, path, "C_GetFunctionList", null, false);
            Method slots = wrapper.getMethod("C_GetSlotList", boolean.class);
            long[] present = (long[]) slots.invoke(p11, true);
            System.out.println("TOKEN_PRESENT_SLOTS=" + present.length);
            System.out.println("RESULT=" + (present.length > 0 ? "TOKEN_PRESENT" : "NO_TOKEN"));
        } catch (Throwable failure) {
            if (failure instanceof InvocationTargetException && failure.getCause() != null) failure = failure.getCause();
            System.err.println("RESULT=ERROR " + failure.getClass().getName() + ": " + failure.getMessage());
            System.exit(1);
        }
    }
}
