import java.applet.Applet;
import java.awt.Label;
import java.lang.reflect.Method;

/** Local synthetic applet. No token, file, credential, or signing access. */
public final class FixtureApplet extends Applet {
    private Label label;
    private volatile boolean started;
    public void init() { label = new Label("JAVA INIT"); add(label); }
    public void start() { started = true; label.setText("JAVA START"); }
    public void stop() { started = false; }
    public String ping(String challenge) {
        return started && "MKSign-fixture-v1".equals(challenge) ? "JAVA_OK" : "NOT_READY";
    }
    public String runtime() { return System.getProperty("java.version"); }
    public String environment() {
        String home;
        try { home = System.getProperty("java.home"); } catch (SecurityException e) { home = "restricted by Java sandbox"; }
        return "version=" + runtime() + "; arch=" + System.getProperty("os.arch") + "; home=" + home;
    }
    public String roundtrip(String challenge) {
        if (!"JAVA_OK".equals(ping(challenge))) return "NOT_READY";
        try {
            Class<?> bridge = Class.forName("netscape.javascript.JSObject");
            Object window = bridge.getMethod("getWindow", Applet.class).invoke(null, this);
            Method call = bridge.getMethod("call", String.class, Object[].class);
            Object reply = call.invoke(window, new Object[] { "fixtureCallback", new Object[] { challenge } });
            return "ACK".equals(String.valueOf(reply)) ? "ROUNDTRIP_PASS" : "CALLBACK_MISMATCH";
        } catch (Exception ex) { return "CALLBACK_ERROR:" + ex.getClass().getSimpleName(); }
    }
}
