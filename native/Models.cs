using System.Collections.ObjectModel;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;

namespace JuiceDash.Native;

public sealed class GameEntry : INotifyPropertyChanged
{
    private bool _favorite;
    private string _coverUrl = "";
    private string _heroUrl = "";
    private string _description = "";
    private string _releaseYear = "";
    private string _genre = "";
    private string _metacritic = "";
    private string _imdb = "";
    public string Id { get; set; } = "";
    public string Name { get; set; } = "";
    public string Store { get; set; } = "Local";
    public string Target { get; set; } = "";
    public string SteamId { get; set; } = "";
    public string Root { get; set; } = "";
    public bool Favorite { get => _favorite; set => Set(ref _favorite, value); }
    public string CoverUrl { get => _coverUrl; set => Set(ref _coverUrl, value); }
    public string HeroUrl { get => _heroUrl; set => Set(ref _heroUrl, value); }
    public string Description { get => _description; set => Set(ref _description, value); }
    public string ReleaseYear { get => _releaseYear; set => Set(ref _releaseYear, value); }
    public string Genre { get => _genre; set => Set(ref _genre, value); }
    public string Metacritic { get => _metacritic; set => Set(ref _metacritic, value); }
    public string Imdb { get => _imdb; set => Set(ref _imdb, value); }
    public event PropertyChangedEventHandler? PropertyChanged;
    private void Set<T>(ref T field, T value, [CallerMemberName] string? propertyName = null)
    {
        if (EqualityComparer<T>.Default.Equals(field, value)) return;
        field = value;
        PropertyChanged?.Invoke(this, new PropertyChangedEventArgs(propertyName));
    }
    public static string MakeId(string target) =>
        Convert.ToHexString(SHA256.HashData(Encoding.UTF8.GetBytes(target.ToLowerInvariant())))[..20];
}

public sealed class GamePreference
{
    public bool Favorite { get; set; }
    public string SteamId { get; set; } = "";
    public string CoverUrl { get; set; } = "";
    public string HeroUrl { get; set; } = "";
    public string Name { get; set; } = "";
    public string Description { get; set; } = "";
    public string ReleaseYear { get; set; } = "";
    public string Genre { get; set; } = "";
    public string Metacritic { get; set; } = "";
    public string Imdb { get; set; } = "";
}

public sealed class AppSettings
{
    public List<string> ScanFolders { get; set; } = [];
    public List<string> ManualExecutables { get; set; } = [];
    public Dictionary<string, GamePreference> Games { get; set; } = new(StringComparer.OrdinalIgnoreCase);
    public string Theme { get; set; } = "Midnight";
    public string Accent { get; set; } = "#70DAFF";
    public string BackgroundGameId { get; set; } = "";
    public string ApiKeyProtected { get; set; } = "";
    public string OmdbKeyProtected { get; set; } = "";
    public bool LookUpOnline { get; set; } = true;
    public bool UseAiClassification { get; set; }
}

public static class SettingsStore
{
    public static readonly string Dir = Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData), "JuiceDashNative");
    public static readonly string Pathname = Path.Combine(Dir, "settings.json");
    private static readonly JsonSerializerOptions Options = new() { WriteIndented = true, PropertyNameCaseInsensitive = true };
    public static AppSettings Load()
    {
        Directory.CreateDirectory(Dir);
        try
        {
            if (File.Exists(Pathname))
                return JsonSerializer.Deserialize<AppSettings>(File.ReadAllText(Pathname), Options) ?? new();
        }
        catch { /* corrupt settings are not used; app remains accessible */ }
        var cfg = new AppSettings();
        // Import folder selections from the previous Go dashboard without modifying its files.
        try
        {
            var legacy = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData), "JuiceDash", "sources.json");
            if (File.Exists(legacy))
            {
                using var doc = JsonDocument.Parse(File.ReadAllText(legacy));
                foreach (var property in doc.RootElement.EnumerateObject())
                {
                    if (property.Name.Equals("Folders", StringComparison.OrdinalIgnoreCase) && property.Value.ValueKind == JsonValueKind.Array)
                        cfg.ScanFolders.AddRange(property.Value.EnumerateArray().Select(x => x.GetString() ?? "").Where(Directory.Exists));
                    if (property.Name.Equals("Manual", StringComparison.OrdinalIgnoreCase) && property.Value.ValueKind == JsonValueKind.Array)
                        cfg.ManualExecutables.AddRange(property.Value.EnumerateArray().Select(x => x.GetString() ?? "").Where(File.Exists));
                }
            }
        }
        catch { }
        return cfg;
    }
    public static void Save(AppSettings settings)
    {
        Directory.CreateDirectory(Dir);
        string temporary = Pathname + ".tmp";
        File.WriteAllText(temporary, JsonSerializer.Serialize(settings, Options));
        File.Move(temporary, Pathname, true);
    }
    public static string Encrypt(string secret)
    {
        if (string.IsNullOrWhiteSpace(secret)) return "";
        var data = Encoding.UTF8.GetBytes(secret.Trim());
        return Convert.ToBase64String(ProtectedData.Protect(data, null, DataProtectionScope.CurrentUser));
    }
    public static string Decrypt(string protectedValue)
    {
        try
        {
            return string.IsNullOrWhiteSpace(protectedValue) ? "" : Encoding.UTF8.GetString(
                ProtectedData.Unprotect(Convert.FromBase64String(protectedValue), null, DataProtectionScope.CurrentUser));
        }
        catch { return ""; }
    }
    public static void ApplyPreference(GameEntry game, AppSettings cfg)
    {
        if (!cfg.Games.TryGetValue(game.Id, out var p)) return;
        game.Favorite = p.Favorite;
        if (!string.IsNullOrEmpty(p.SteamId)) game.SteamId = p.SteamId;
        if (!string.IsNullOrEmpty(p.Name)) game.Name = p.Name;
        game.CoverUrl = p.CoverUrl;
        game.HeroUrl = p.HeroUrl;
        game.Description = p.Description;
        game.ReleaseYear = p.ReleaseYear;
        game.Genre = p.Genre;
        game.Metacritic = p.Metacritic;
        game.Imdb = p.Imdb;
    }
    public static void Remember(GameEntry game, AppSettings cfg)
    {
        cfg.Games[game.Id] = new GamePreference
        {
            Favorite = game.Favorite, SteamId = game.SteamId, Name = game.Name,
            CoverUrl = game.CoverUrl, HeroUrl = game.HeroUrl, Description = game.Description,
            ReleaseYear = game.ReleaseYear, Genre = game.Genre,
            Metacritic = game.Metacritic, Imdb = game.Imdb
        };
        Save(cfg);
    }
}
