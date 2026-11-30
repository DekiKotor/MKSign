import javax.net.ssl.HttpsURLConnection;
import java.net.URL;
public class P21TLS {
 public static void main(String[] args) throws Exception {
  System.out.println("java="+System.getProperty("java.version"));
  for(String a: args) {
   HttpsURLConnection c=(HttpsURLConnection)new URL(a).openConnection();
   c.setConnectTimeout(7000); c.setReadTimeout(7000); c.setInstanceFollowRedirects(false); c.setRequestMethod("HEAD");
   try {System.out.println(a+" HTTP "+c.getResponseCode());}
   catch(Exception e){System.out.println(a); for(Throwable x=e;x!=null;x=x.getCause()) System.out.println(x);}
   finally {c.disconnect();}
  }
 }
}
