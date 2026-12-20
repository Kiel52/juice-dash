using System.Runtime.InteropServices;
using System.Windows;
using System.Windows.Interop;
namespace JuiceDash.Native;
public static class DarkChrome {
 [DllImport("dwmapi.dll")] static extern int DwmSetWindowAttribute(IntPtr hwnd,int attr,ref int value,int size);
 public static void Apply(Window w){w.SourceInitialized+=(_,_)=>{int v=1;var h=new WindowInteropHelper(w).Handle; if(DwmSetWindowAttribute(h,20,ref v,4)!=0)DwmSetWindowAttribute(h,19,ref v,4);};}
}
