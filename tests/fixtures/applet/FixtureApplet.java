import java.applet.Applet;
import java.awt.Label;
import java.lang.reflect.Method;

public final class FixtureApplet extends Applet {
    private Label state;

    public void init() {
        state = new Label("INIT");
        add(state);
    }

    public void start() {
        state.setText("START");
    }

    public String echo(String value) {
        if (!"START".equals(state.getText()) || !"mk-fixture-v1".equals(value)) {
            return "UNEXPECTED_INPUT";
        }
        try {
            Class<?> jsObject = Class.forName("netscape.javascript.JSObject");
            Method getWindow = jsObject.getMethod("getWindow", Applet.class);
            Object window = getWindow.invoke(null, this);
            Method call = jsObject.getMethod("call", String.class, Object[].class);
            Object response = call.invoke(window, "fixtureCallback", new Object[] { value });
            return "JS_ROUNDTRIP:" + response;
        } catch (ReflectiveOperationException | SecurityException error) {
            return "BRIDGE_BLOCKED:" + error.getClass().getSimpleName();
        }
    }
}
