using System.Diagnostics;
using System.Text.Json;
using System.Text.RegularExpressions;

namespace JuiceDash.Native;

public static class GameScanner
{
    static readonly Regex BadName = new(@"(?i)(unins|uninstall|setup|installer|crash|redist|vc_redist|vcredist|directx|dxsetup|anticheat|report|updater|update|service|helper|benchmark|diagnostic|config|unitycrash|repair)", RegexOptions.Compiled);
    static readonly HashSet<string> IgnoreDirs = new(StringComparer.OrdinalIgnoreCase)
    {
        "Windows","ProgramData","AppData","node_modules","__Installer","_CommonRedist",
        "Redist","DirectX","Engine","EasyAntiCheat","Prerequisites","Support","Extras",".git"
    };
    public static Task<List<GameEntry>> ScanAsync(AppSettings cfg, CancellationToken token) =>
        Task.Run(() => Scan(cfg, token), token);
    public static List<GameEntry> Scan(AppSettings cfg, CancellationToken ct)
    {
        var all = new Dictionary<string, GameEntry>(StringComparer.OrdinalIgnoreCase);
        void Add(GameEntry g)
        {
            if (string.IsNullOrWhiteSpace(g.Target) || string.IsNullOrWhiteSpace(g.Name)) return;
            g.Id = GameEntry.MakeId(g.Target);
            if (!all.ContainsKey(g.Target))
            {
                SettingsStore.ApplyPreference(g, cfg);
                all[g.Target] = g;
            }
        }
        var steamRoots = SteamRoots();
        foreach (var root in steamRoots)
        {
            ct.ThrowIfCancellationRequested();
            var apps = Path.Combine(root,"steamapps");
            foreach (var acf in SafeFiles(apps,"appmanifest_*.acf"))
            {
                try
                {
                    var source = File.ReadAllText(acf);
                    string? Get(string field) => Regex.Match(source, "\""+field+"\"\\s+\"([^\"]*)\"",RegexOptions.IgnoreCase).Groups[1].Value;
                    var id = Get("appid");
                    var name = Get("name");
                    var status = int.TryParse(Get("StateFlags"),out var n) ? n : 0;
                    if (string.IsNullOrWhiteSpace(id) || string.IsNullOrWhiteSpace(name) || (status & 4)==0 || id=="228980") continue;
                    Add(new GameEntry { Name=name,Store="Steam", SteamId=id,
                        Target="steam://rungameid/"+id,Root=Path.Combine(apps,"common",Get("installdir")??"")});
                }
                catch { }
            }
        }
        string epic = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.CommonApplicationData),"Epic","EpicGamesLauncher","Data","Manifests");
        foreach (string itemPath in SafeFiles(epic,"*.item"))
        {
            try
            {
                using var d = JsonDocument.Parse(File.ReadAllText(itemPath).TrimStart('\uFEFF'));
                var r=d.RootElement;
                string Get(string n) => r.TryGetProperty(n,out var x) && x.ValueKind==JsonValueKind.String ? x.GetString()??"" : "";
                if(r.TryGetProperty("bIsIncompleteInstall",out var incomplete)&&incomplete.ValueKind==JsonValueKind.True)continue;
                var name=Get("DisplayName");var app=Get("AppName");var root=Get("InstallLocation");
                if (!Directory.Exists(root) || !Regex.IsMatch(app,@"^[\w.\-]+$"))continue;
                Add(new GameEntry { Name=name,Store="Epic",Target="com.epicgames.launcher://apps/"+app+"?action=launch&silent=true",Root=root});
            }
            catch { }
        }
        var paths = new HashSet<string>(cfg.ScanFolders.Where(Directory.Exists),StringComparer.OrdinalIgnoreCase);
        foreach(var drive in DriveInfo.GetDrives().Where(d=>d.IsReady && d.DriveType==DriveType.Fixed))
        {
            foreach(var folder in new[]{"Games","Jogos","GOG Games","EA Games","Ubisoft Games","PC Games","SteamLibrary/steamapps/common","Epic Games","Program Files/Epic Games","Program Files (x86)/GOG Galaxy/Games"})
            {
                var p=Path.Combine(drive.RootDirectory.FullName,folder);
                if(Directory.Exists(p)) paths.Add(p);
            }
        }
        foreach(var desktop in new[]{Environment.GetFolderPath(Environment.SpecialFolder.DesktopDirectory),
                    Environment.GetFolderPath(Environment.SpecialFolder.CommonDesktopDirectory)})
        {
            if(Directory.Exists(desktop)) paths.Add(desktop);
        }
        foreach(var folder in paths)
        {
            ct.ThrowIfCancellationRequested();
            // Limit recursion to avoid entire disks and tool folders.
            foreach(var file in Walk(folder,0,7,ct))
            {
                var extension=Path.GetExtension(file);
                if(extension.Equals(".lnk",StringComparison.OrdinalIgnoreCase))
                {
                    try
                    {
                        var name=Path.GetFileNameWithoutExtension(file).Replace(" - Atalho","",StringComparison.OrdinalIgnoreCase);
                        if(BadName.IsMatch(name) || IsUtility(name))continue;
                        // shortcuts resolve through Windows Shell at launch
                        Add(new GameEntry { Name=name,Store="Atalho",Target=file,Root=folder });
                    }
                    catch { }
                }
                else if(extension.Equals(".exe",StringComparison.OrdinalIgnoreCase) && !BadName.IsMatch(Path.GetFileName(file)))
                {
                    var name=Path.GetFileNameWithoutExtension(file);
                    if(IsUtility(name))continue;
                    if(name.Equals("game",StringComparison.OrdinalIgnoreCase)||name.Equals("launcher",StringComparison.OrdinalIgnoreCase))
                        name=Path.GetFileName(Path.GetDirectoryName(file))??name;
                    name=Regex.Replace(name,@"(?i)(-win(32|64))?(-shipping|[-_]x64|[-_]win64)$","").Replace("_"," ");
                    Add(new GameEntry {Name=name,Store="Pasta",Target=file,Root=folder});
                }
            }
        }
        foreach(var file in cfg.ManualExecutables.Where(File.Exists))
            Add(new GameEntry{Name=Path.GetFileNameWithoutExtension(file),Store="Manual",Target=file});
        return all.Values.OrderBy(g=>g.Name,StringComparer.CurrentCultureIgnoreCase).ToList();
    }
    static IEnumerable<string> Walk(string dir,int depth,int max,CancellationToken ct)
    {
        if(depth>max || ct.IsCancellationRequested)return [];
        IEnumerable<string> files;
        try { files=Directory.EnumerateFiles(dir).ToArray(); }catch{return [];}
        var items=new List<string>(files.Where(f=>Path.GetExtension(f).Equals(".exe",StringComparison.OrdinalIgnoreCase) || Path.GetExtension(f).Equals(".lnk",StringComparison.OrdinalIgnoreCase)));
        if(depth==max)return items;
        IEnumerable<string> dirs;
        try { dirs=Directory.EnumerateDirectories(dir).ToArray(); }catch{return items;}
        foreach(var sub in dirs)
        {
            if(ct.IsCancellationRequested)break;
            if(IgnoreDirs.Contains(Path.GetFileName(sub)))continue;
            try{ if((File.GetAttributes(sub) & FileAttributes.ReparsePoint)!=0) continue; }catch{continue;}
            items.AddRange(Walk(sub,depth+1,max,ct));
        }
        return items;
    }
    static bool IsUtility(string s) => Regex.IsMatch(s,@"(?i)^(firefox|chrome|edge|steam|ea|ubisoft|epic|vortex|blender|godot|github|hydra|xenia|audio|anydesk|remote|mouse|msi|lossless|anker|discord|spotify|obs|notepad)");
    static IEnumerable<string> SafeFiles(string directory,string pattern)
    {
        try{return Directory.Exists(directory)?Directory.GetFiles(directory,pattern):[];}catch{return [];}
    }
    static IEnumerable<string> SteamRoots()
    {
        var roots=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        try
        {
            using var key=Microsoft.Win32.Registry.CurrentUser.OpenSubKey(@"Software\Valve\Steam");
            var root=key?.GetValue("SteamPath") as string;
            if(!string.IsNullOrWhiteSpace(root))roots.Add(root.Replace('/','\\'));
        }catch{}
        var standard=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.ProgramFilesX86),"Steam");
        if(Directory.Exists(standard))roots.Add(standard);
        foreach(var s in roots.ToArray())
        {
            try
            {
                var vdf=File.ReadAllText(Path.Combine(s,"steamapps","libraryfolders.vdf"));
                foreach(Match m in Regex.Matches(vdf,"\"path\"\\s+\"([^\"]+)\"",RegexOptions.IgnoreCase))
                    roots.Add(m.Groups[1].Value.Replace(@"\\",@"\"));
            }catch{}
        }
        return roots.Where(Directory.Exists);
    }
    public static void Launch(GameEntry game)
    {
        string target=game.Target;
        if(!target.StartsWith("steam://",StringComparison.OrdinalIgnoreCase) && !target.StartsWith("com.epicgames.launcher://",StringComparison.OrdinalIgnoreCase) && !File.Exists(target))
            throw new FileNotFoundException("Arquivo do jogo não encontrado",target);
        var info = new ProcessStartInfo { FileName=target, UseShellExecute=true };
        if(File.Exists(target)) info.WorkingDirectory=Path.GetDirectoryName(target)??"";
        Process.Start(info);
    }
}
