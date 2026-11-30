package mksign.catalog;
import java.nio.file.*;
import java.util.jar.*;
import java.io.*;
public class AgentTest {
  public static void main(String[] args) throws Exception {
    Path d=Files.createTempDirectory("catalog-test");
    Path p=Files.createFile(d.resolve("private-291"));
    Path newer=Files.createFile(d.resolve("external-513"));
    Path older=Files.createFile(d.resolve("external-151"));
    Path same=Files.createFile(d.resolve("external-291"));
    Path alias=Files.createLink(d.resolve("alias"),p);
    Object[] selected=Agent.select(new Object[]{newer,older,same,alias},p,x->(Path)x);
    if(selected.length!=1||selected[0]!=alias)throw new AssertionError();
    if(Agent.select(new Object[]{p,alias},p,x->(Path)x)[0]!=p)throw new AssertionError("duplicate records did not preserve first");
    for(Object[] rejected:new Object[][]{{same}}) {
      try {Agent.select(rejected,p,x->(Path)x);throw new AssertionError();}
      catch(SecurityException expected){}
    }
    try(JarFile jar=new JarFile(args[0]); InputStream in=jar.getInputStream(jar.getJarEntry(Agent.TARGET+".class"))) {
      ByteArrayOutputStream out=new ByteArrayOutputStream();
      byte[] buf=new byte[4096]; int n;
      while((n=in.read(buf))!=-1)out.write(buf,0,n);
      byte[] real=out.toByteArray();
      if(java.util.Arrays.equals(real,Agent.patch(real)))throw new AssertionError();
      real[real.length-1]^=1;
      try {Agent.patch(real);throw new AssertionError();}catch(SecurityException expected){}
    }
    for(Path f:new Path[]{alias,same,older,newer,p,d})Files.delete(f);
    System.out.println("PASS: private/alias, external newer/older/same-version, missing/duplicate, genuine transformation, changed-class rejection");
  }
}
