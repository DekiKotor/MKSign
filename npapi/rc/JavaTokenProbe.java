import java.lang.reflect.*;
import java.nio.file.*;
import java.security.*;
import java.io.*;
import java.util.*;

/** Standalone Java 8 x86 PKCS#11 readiness check. Only trusted vendor DLLs
 * selected and validated by the calling script. No applet, sessions, PIN,
 * certificate enumeration or signature operation. */
public final class JavaTokenProbe {
    private static String sha(Path p) throws Exception {
        MessageDigest md=MessageDigest.getInstance("SHA-256");
        try(InputStream in=Files.newInputStream(p)) {
            byte[] b=new byte[32768]; int n;
            while((n=in.read(b))!=-1) md.update(b,0,n);
        }
        StringBuilder s=new StringBuilder();
        for(byte b:md.digest()) s.append(String.format(Locale.ROOT,"%02x", b&255));
        return s.toString();
    }
    private static int check(String[] args) throws Exception {
        if(args.length!=2 || !args[1].matches("(?i)[a-f0-9]{64}")) return 64;
        if(!"1.8.0_291".equals(System.getProperty("java.version")) || !"32".equals(System.getProperty("sun.arch.data.model"))) {
            System.out.println("JAVA_TOKEN_PROBE=FAIL WRONG_RUNTIME"); return 2;
        }
        Path p=Paths.get(args[0]);
        if(!p.isAbsolute() || !Files.isRegularFile(p,LinkOption.NOFOLLOW_LINKS) || !sha(p).equalsIgnoreCase(args[1])) {
            System.out.println("JAVA_TOKEN_PROBE=FAIL LIBRARY_IDENTITY"); return 2;
        }
        System.out.println("JAVA_VERSION="+System.getProperty("java.version"));
        System.out.println("JAVA_ARCH="+System.getProperty("os.arch"));
        Class<?> wrapper=Class.forName("sun.security.pkcs11.wrapper.PKCS11");
        Class<?> initArgs=Class.forName("sun.security.pkcs11.wrapper.CK_C_INITIALIZE_ARGS");
        Method getInstance=wrapper.getMethod("getInstance",String.class,String.class,initArgs,boolean.class);
        Object pkcs=getInstance.invoke(null,p.toString(),"C_GetFunctionList",null,false);
        boolean ok=false;
        try {
            wrapper.getMethod("C_GetInfo").invoke(pkcs);
            Method slots=wrapper.getMethod("C_GetSlotList",boolean.class);
            long[] all=(long[])slots.invoke(pkcs,false), present=(long[])slots.invoke(pkcs,true);
            if(all.length>1024 || present.length>1024) throw new IOException("slot limit");
            for(long id:all) wrapper.getMethod("C_GetSlotInfo",long.class).invoke(pkcs,id);
            for(long id:present) wrapper.getMethod("C_GetTokenInfo",long.class).invoke(pkcs,id);
            System.out.println("JAVA_PKCS11_INITIALIZED=true");
            System.out.println("JAVA_PKCS11_SLOTS="+all.length);
            System.out.println("JAVA_PKCS11_TOKENS="+present.length);
            ok=true;
        } finally {
            wrapper.getMethod("C_Finalize",Object.class).invoke(pkcs,new Object[]{null});
        }
        System.out.println("JAVA_TOKEN_PROBE="+(ok?"PASS":"FAIL")+" SIGNING_VERIFIED=false");
        return ok?0:2;
    }
    public static void main(String[] args) {
        try {System.exit(check(args));}
        catch(Throwable e) {
            Throwable cause=e instanceof InvocationTargetException?((InvocationTargetException)e).getTargetException():e;
            System.err.println("JAVA_TOKEN_PROBE=FAIL ERROR_CLASS="+cause.getClass().getSimpleName());
            if(cause.getClass().getName().equals("sun.security.pkcs11.wrapper.PKCS11Exception")) {
                try {System.err.println("PKCS11_ERROR_CODE="+cause.getClass().getMethod("getErrorCode").invoke(cause));}catch(Exception ignored){}
            }
            System.exit(3);
        }
    }
}
