package mksign.catalog;
import java.io.*;
import java.lang.instrument.*;
import java.nio.file.*;
import java.security.*;
import java.util.*;
import org.objectweb.asm.*;

public final class Agent {
  static final String TARGET="com/sun/deploy/config/JREInfo", DESC="()[Lcom/sun/deploy/config/JREInfo;";
  static final String SHA="9f6eed4084fb3e0b961c9e00d240766c7d5b02b27995fff3f42af02a91eab122";
  static Path log;
  static String pid;
  static void event(String s) throws IOException {
    Files.write(log, (pid+" "+s+"\n").getBytes("UTF-8"), StandardOpenOption.CREATE,StandardOpenOption.APPEND);
  }
  public static void premain(String args, Instrumentation inst) throws Exception {
    Path dir=Paths.get(System.getenv("MKSIGN_CATALOG_DIR"));
    log=dir.resolve("catalog-events.txt");
    pid=java.lang.management.ManagementFactory.getRuntimeMXBean().getName().split("@",2)[0];
    event("START");
    try {
    for(Class<?> c:inst.getAllLoadedClasses()) if(c.getName().equals(TARGET.replace('/','.'))) throw new IllegalStateException("target already loaded");
    inst.addTransformer(new ClassFileTransformer() {
      public byte[] transform(ClassLoader loader,String name,Class<?> type,ProtectionDomain domain,byte[] bytes) {
        if(!TARGET.equals(name))return null;
        try {
          byte[] out=patch(bytes);
          event("TRANSFORM");
          return out;
        } catch(Throwable e) {
          failure(e);
          // Transformer exceptions are ignored by Instrumentation. Do not load the original class.
          return new byte[]{0};
        }
      }
    });
    } catch (Throwable e) { failure(e); throw e; }
  }
  static void failure(Throwable e) {
    try {
      event("REJECT "+e.getClass().getName()+" "+String.valueOf(e.getMessage()).replaceAll("[\\r\\n]", " ").substring(0, Math.min(240, String.valueOf(e.getMessage()).length())));
      int i=0; for(StackTraceElement f:e.getStackTrace()) {if(i++ == 8) break; event("STACK "+f);}
    } catch(IOException ignored){}
  }
  static byte[] patch(byte[] bytes) throws Exception {
    StringBuilder h=new StringBuilder();
    for(byte b:MessageDigest.getInstance("SHA-256").digest(bytes))h.append(String.format("%02x",b&255));
    if(!SHA.equals(h.toString()))throw new SecurityException("unexpected target SHA-256");
    ClassReader r=new ClassReader(bytes);
    if(!TARGET.equals(r.getClassName()))throw new SecurityException("unexpected target class");
    ClassWriter w=new ClassWriter(r,ClassWriter.COMPUTE_MAXS);
    int[] count={0};
    r.accept(new ClassVisitor(Opcodes.ASM9,w) {
      public MethodVisitor visitMethod(int access,String name,String desc,String sig,String[] exceptions) {
        MethodVisitor m=super.visitMethod(access,name,desc,sig,exceptions);
        if(!name.equals("getValidSorted")||!desc.equals(DESC)||(access&Opcodes.ACC_STATIC)==0)return m;
        count[0]++;
        return new MethodVisitor(Opcodes.ASM9,m) {
          public void visitInsn(int op) {
            if(op==Opcodes.ARETURN) {
              super.visitMethodInsn(Opcodes.INVOKESTATIC,"mksign/catalog/Agent","filter","([Ljava/lang/Object;)[Ljava/lang/Object;",false);
              super.visitTypeInsn(Opcodes.CHECKCAST,"[L"+TARGET+";");
            }
            super.visitInsn(op);
          }
        };
      }
    },0);
    if(count[0]!=1)throw new SecurityException("unexpected target descriptor");
    return w.toByteArray();
  }
  public static Object[] filter(Object[] items) {
    try {
      event("FILTER_ENTER");
      Path expected=Paths.get(System.getenv("MKSIGN_PRIVATE_JAVAW")).toRealPath();
      Object[] chosen=select(items,expected, item -> {
        Object p=item.getClass().getMethod("getPath").invoke(item);
        event("CANDIDATE "+p);
        return Paths.get((String)p);
      });
      event("SELECT "+expected);
      return chosen;
    } catch(Exception e) {
      failure(e);
      throw new IllegalStateException("private JRE selection rejected",e);
    }
  }
  interface PathOf { Path path(Object value) throws Exception; }
  static Object[] select(Object[] items,Path expected,PathOf pathOf) throws Exception {
    Object[] chosen=Arrays.copyOf(items,1);
    int matches=0;
    for(Object item:items) {
      Path actual=pathOf.path(item);
      if(actual.isAbsolute() && Files.exists(actual) && Files.isSameFile(expected,actual)) {
        if(matches==0) chosen[0]=item;
        matches++;
      }
    }
    if(matches==0)throw new SecurityException("no verified private candidate");
    return chosen;
  }
}
