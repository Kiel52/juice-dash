using System.Diagnostics;
var root=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"JuiceDashPreview");
if(args.Length!=3||!int.TryParse(args[0],out var pid))return 2;
var current=Path.GetFullPath(args[1]);var stage=Path.GetFullPath(args[2]);
if(!string.Equals(Path.GetDirectoryName(current),root,StringComparison.OrdinalIgnoreCase)||!string.Equals(Path.GetDirectoryName(stage),root,StringComparison.OrdinalIgnoreCase)||!Path.GetFileName(stage).StartsWith("stage-")||current==stage)return 3;
if(!File.Exists(Path.Combine(stage,"JuiceDash.exe")))return 4;
var backup=current+".backup-"+Guid.NewGuid().ToString("N");
try{try{using var old=Process.GetProcessById(pid);if(!old.WaitForExit(30000))return 5;}catch(ArgumentException){}
Directory.Move(current,backup);Directory.Move(stage,current);
using var p=Process.Start(new ProcessStartInfo(Path.Combine(current,"JuiceDash.exe")){WorkingDirectory=current,UseShellExecute=false})??throw new Exception("Start failed");
if(p.WaitForExit(5000))throw new Exception("Startup failed");return 0;
}catch{if(Directory.Exists(backup)){if(Directory.Exists(current))Directory.Move(current,current+".failed-"+Guid.NewGuid().ToString("N"));Directory.Move(backup,current);Process.Start(new ProcessStartInfo(Path.Combine(current,"JuiceDash.exe")){WorkingDirectory=current});}return 1;}
