import java.io.*;
import java.nio.file.*;
import java.security.*;
import java.security.cert.Certificate;
import java.security.cert.X509Certificate;
import java.security.cert.CertificateExpiredException;
import java.security.cert.CertificateNotYetValidException;
import java.util.*;
import java.util.jar.*;

/** Run with the pinned Java 8 JRE. Verifies archive entry coverage only.
 * Does not load classes, execute applets, change security properties, or
 * establish certificate trust, timestamp trust, revocation, or approval. */
public final class JarCoverage {
    private static final long MAX = 256L * 1024 * 1024;
    private static final int MAX_ENTRIES = 20000;
    private static String hex(byte[] bytes) {
        StringBuilder b = new StringBuilder();
        for (byte v : bytes) b.append(String.format(Locale.ROOT, "%02x", v & 255));
        return b.toString();
    }
    private static String sha(Path path) throws Exception {
        MessageDigest d = MessageDigest.getInstance("SHA-256");
        long total = 0;
        try (InputStream in = Files.newInputStream(path)) {
            byte[] b = new byte[32768]; int n;
            while ((n = in.read(b)) != -1) { total += n; if(total > MAX) throw new IOException("file limit"); d.update(b, 0, n); }
        }
        return hex(d.digest());
    }
    private static boolean metadata(String name) {
        String u = name.toUpperCase(Locale.ROOT);
        if (!u.startsWith("META-INF/")) return false;
        String n = u.substring(9);
        if(n.indexOf('/') >= 0) return false;
        if(n.equals("MANIFEST.MF") || n.endsWith(".SF") || n.endsWith(".RSA") || n.endsWith(".DSA") || n.endsWith(".EC")) return true;
        if(!n.startsWith("SIG-")) return false;
        int dot = n.lastIndexOf('.');
        return dot < 0 || n.substring(dot+1).matches("[A-Z0-9]{1,3}");
    }
    private static String normal(String name) {
        if(name.startsWith("./")) name = name.substring(2);
        if(name.startsWith("/")) name = name.substring(1);
        return name;
    }
    private static int inspect(Path path, String expected) throws Exception {
        if (!expected.matches("(?i)[0-9a-f]{64}") || !sha(path).equalsIgnoreCase(expected)) throw new SecurityException("hash mismatch");
        System.out.println("JAVA_VERSION=" + System.getProperty("java.version"));
        System.out.println("JAVA_ARCH=" + System.getProperty("os.arch"));
        System.out.println("JAR_DISABLED_ALGORITHMS=" + Security.getProperty("jdk.jar.disabledAlgorithms"));
        int signed = 0, unsigned = 0, missing = 0;
        long total = 0;
        Set<String> names = new HashSet<String>(), signers = new TreeSet<String>();
        List<Manifest> declarations = new ArrayList<Manifest>();
        try (JarFile jar = new JarFile(path.toFile(), true)) {
            if(jar.size() > MAX_ENTRIES) throw new IOException("entry limit");
            Enumeration<JarEntry> entries = jar.entries();
            byte[] b = new byte[32768];
            while(entries.hasMoreElements()) {
                JarEntry entry = entries.nextElement();
                if(!names.add(normal(entry.getName()))) throw new SecurityException("duplicate normalized entry");
                if(entry.isDirectory()) continue;
                boolean declaration = metadata(entry.getName()) && (entry.getName().equalsIgnoreCase("META-INF/MANIFEST.MF") || entry.getName().toUpperCase(Locale.ROOT).endsWith(".SF"));
                ByteArrayOutputStream buffer = declaration ? new ByteArrayOutputStream() : null;
                try(InputStream in = jar.getInputStream(entry)) {
                    int n;
                    while((n = in.read(b)) != -1) {
                        total += n;
                        if(total > MAX) throw new IOException("expanded byte limit");
                        if(buffer != null) { if(buffer.size()+n>8*1024*1024) throw new IOException("signature metadata limit"); buffer.write(b,0,n); }
                    }
                }
                if(buffer != null) declarations.add(new Manifest(new ByteArrayInputStream(buffer.toByteArray())));
                if(metadata(entry.getName())) continue;
                CodeSigner[] cs = entry.getCodeSigners();
                if(cs == null || cs.length == 0) { unsigned++; continue; }
                signed++;
                for(CodeSigner signer : cs) {
                    Certificate cert = signer.getSignerCertPath().getCertificates().get(0);
                    String fp = hex(MessageDigest.getInstance("SHA-256").digest(cert.getEncoded()));
                    Timestamp ts = signer.getTimestamp();
                    signers.add("SIGNER_CERT_SHA256="+fp+" TIMESTAMP_PRESENT="+(ts!=null)+(ts==null?"":" TIMESTAMP_UTC_EPOCH_MS="+ts.getTimestamp().getTime()));
                    if(cert instanceof X509Certificate) {
                        X509Certificate x=(X509Certificate)cert;
                        String validity="VALID_NOW";
                        try{x.checkValidity();}catch(CertificateExpiredException e){validity="EXPIRED";}catch(CertificateNotYetValidException e){validity="NOT_YET_VALID";}
                        signers.add("SIGNER_VALIDITY_SHA256="+fp+" NOT_BEFORE_UTC="+x.getNotBefore().toInstant()+" NOT_AFTER_UTC="+x.getNotAfter().toInstant()+" CURRENT_VALIDITY="+validity);
                    }
                }
            }
            for(Manifest declaration: declarations) for(String name: declaration.getEntries().keySet()) if(!names.contains(normal(name))) missing++;
        }
        if(!sha(path).equalsIgnoreCase(expected)) throw new SecurityException("artifact changed while inspecting");
        for(String signer: signers) System.out.println(signer);
        System.out.println("SIGNED_PAYLOAD_ENTRIES="+signed+" UNSIGNED_PAYLOAD_ENTRIES="+unsigned+" MISSING_DECLARED_ENTRIES="+missing);
        boolean pass=signed>0 && unsigned==0 && missing==0;
        System.out.println("JAR_COVERAGE="+(pass?"PASS":"FAIL"));
        System.out.println("SIGNER_TRUST=NOT_ESTABLISHED TIMESTAMP_TRUST=NOT_ESTABLISHED REVOCATION=NOT_ESTABLISHED LIVE_JAVA_APPROVAL=false");
        return pass?0:2;
    }
    public static void main(String[] args) {
        if(args.length!=2) { System.err.println("usage: JarCoverage <jar> <expected-sha256>"); System.exit(64); }
        try { System.exit(inspect(Paths.get(args[0]), args[1])); }
        catch(Exception e) { System.err.println("JAR_COVERAGE=FAIL ERROR_CLASS="+e.getClass().getSimpleName()+" LIVE_JAVA_APPROVAL=false"); System.exit(3); }
    }
}
