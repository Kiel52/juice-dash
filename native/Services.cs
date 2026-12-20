using System.Net.Http;
using System.Net.Http.Headers;
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;
using System.Text.RegularExpressions;

namespace JuiceDash.Native;

public sealed class GameServices
{
    private readonly HttpClient http = new() { Timeout=TimeSpan.FromSeconds(18) };
    public async Task PopulateAsync(GameEntry g, AppSettings settings, CancellationToken ct = default)
    {
        if(!settings.LookUpOnline)return;
        string steamId=g.SteamId;
        if(string.IsNullOrEmpty(steamId))
        {
            using var response=await http.GetAsync("https://store.steampowered.com/api/storesearch/?cc=br&l=portuguese&term="+Uri.EscapeDataString(g.Name),ct);
            if(response.IsSuccessStatusCode)
            {
                using var doc=JsonDocument.Parse(await response.Content.ReadAsStringAsync(ct));
                if(doc.RootElement.TryGetProperty("items",out var matches)&&matches.ValueKind==JsonValueKind.Array)
                {
                    string Norm(string s)=>Regex.Replace(s.ToLowerInvariant().Normalize(NormalizationForm.FormD),@"[^a-z0-9]","");
                    var match=matches.EnumerateArray().FirstOrDefault(x=>x.TryGetProperty("name",out var name)&&Norm(name.GetString()??"")==Norm(g.Name));
                    if(match.ValueKind==JsonValueKind.Object&&match.TryGetProperty("id",out var id))steamId=id.ToString();
                }
            }
        }
        if(!string.IsNullOrWhiteSpace(steamId))
        {
            g.SteamId=steamId;
            g.CoverUrl="https://cdn.cloudflare.steamstatic.com/steam/apps/"+steamId+"/library_600x900.jpg";
            g.HeroUrl="https://cdn.cloudflare.steamstatic.com/steam/apps/"+steamId+"/library_hero.jpg";
            try
            {
                using var result=await http.GetAsync("https://store.steampowered.com/api/appdetails?appids="+steamId+"&l=portuguese&cc=br",ct);
                if(result.IsSuccessStatusCode)
                {
                    using var doc=JsonDocument.Parse(await result.Content.ReadAsStringAsync(ct));
                    var node=doc.RootElement.GetProperty(steamId);
                    if(node.TryGetProperty("success",out var success)&&success.GetBoolean()&&node.TryGetProperty("data",out var data))
                    {
                        if(data.TryGetProperty("short_description",out var description))
                            g.Description=Regex.Replace(description.GetString()??"", "<[^>]*>", "");
                        if(data.TryGetProperty("release_date",out var release)&&release.TryGetProperty("date",out var date))
                            g.ReleaseYear=Regex.Match(date.GetString()??"", @"\b(19|20)\d{2}\b").Value;
                        if(data.TryGetProperty("genres",out var genres)&&genres.ValueKind==JsonValueKind.Array)
                            g.Genre=string.Join(", ",genres.EnumerateArray().Take(3).Select(x=>x.GetProperty("description").GetString()));
                        if(data.TryGetProperty("metacritic",out var mc)&&mc.TryGetProperty("score",out var score))
                            g.Metacritic=score.ToString();
                    }
                }
            }catch(HttpRequestException){}catch(JsonException){}
        }
        // IMDb requires separate licensing or a permitted metadata provider; OMDb provides available IMDb ratings.
        var omdbKey=SettingsStore.Decrypt(settings.OmdbKeyProtected);
        if(!string.IsNullOrWhiteSpace(omdbKey))
        {
            try
            {
                using var resp=await http.GetAsync("https://www.omdbapi.com/?apikey="+Uri.EscapeDataString(omdbKey)+"&t="+Uri.EscapeDataString(g.Name),ct);
                using var doc=JsonDocument.Parse(await resp.Content.ReadAsStringAsync(ct));
                if(doc.RootElement.TryGetProperty("imdbRating",out var imdb)&&imdb.GetString() is string rating && rating!="N/A")g.Imdb=rating;
            }catch{}
        }
    }
    public async Task<string> InterpretAsync(string command, AppSettings cfg, IReadOnlyList<GameEntry> games, CancellationToken ct=default)
    {
        var apiKey=SettingsStore.Decrypt(cfg.ApiKeyProtected);
        if(string.IsNullOrWhiteSpace(apiKey)) return "Configure sua chave da API OpenAI em Configurações.";
        using var request=new HttpRequestMessage(HttpMethod.Post,"https://api.openai.com/v1/responses");
        request.Headers.Authorization=new AuthenticationHeaderValue("Bearer",apiKey);
        var names=games.Select(g=>new {g.Id,g.Name}).Take(150).ToArray();
        var instruction="Você interpreta comandos para a dashboard Windows Juice Dash. Responda SOMENTE JSON compacto com action (launch, background, theme, search, scan, none), gameId (ID exato ou vazio), value (tema Midnight, Ocean ou Crimson, ou busca) e message em português. Escolha IDs apenas da lista fornecida. Nunca execute comandos de sistema, arquivos ou scripts. Se houver ambiguidade, action none.";
        var payload=new {model="gpt-4.1-mini",instructions=instruction,
            input=JsonSerializer.Serialize(new {command,games=names}),text=new{format=new{type="json_object"}}};
        request.Content=new StringContent(JsonSerializer.Serialize(payload),Encoding.UTF8,"application/json");
        using var resp=await http.SendAsync(request,ct);
        if(!resp.IsSuccessStatusCode)return "OpenAI respondeu: "+(int)resp.StatusCode+". Confira sua chave, crédito e conexão.";
        using var response=JsonDocument.Parse(await resp.Content.ReadAsStringAsync(ct));
        var output=response.RootElement.GetProperty("output").EnumerateArray().SelectMany(x=>x.TryGetProperty("content",out var c)&&c.ValueKind==JsonValueKind.Array?c.EnumerateArray().ToArray():[]).FirstOrDefault(x=>x.TryGetProperty("type",out var t)&&t.GetString()=="output_text");
        return output.ValueKind==JsonValueKind.Object&&output.TryGetProperty("text",out var raw)?raw.GetString()??"{}":"{}";
    }
    public async Task<string> LatestReleaseAsync(CancellationToken ct=default)
    {
        using var req=new HttpRequestMessage(HttpMethod.Get,"https://api.github.com/repos/Kiel52/juice-dash/releases/latest");
        req.Headers.UserAgent.ParseAdd("JuiceDashNative/0.4");
        using var resp=await http.SendAsync(req,ct);
        if(!resp.IsSuccessStatusCode)return "Ainda não há um release publicado.";
        using var doc=JsonDocument.Parse(await resp.Content.ReadAsStringAsync(ct));
        string version=doc.RootElement.GetProperty("tag_name").GetString()??"";
        string link=doc.RootElement.GetProperty("html_url").GetString()??"";
        return "Versão publicada: "+version+"\n"+link+"\nInstalação automática ainda indisponível nesta beta.";
    }
}
