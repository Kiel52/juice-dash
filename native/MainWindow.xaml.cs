using System.Windows.Controls.Primitives;
using Microsoft.Win32;
using System.Collections.ObjectModel;
using System.Diagnostics;
using System.Globalization;
using System.Speech.Recognition;
using System.Text.Json;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Input;
using System.Windows.Media.Imaging;

namespace JuiceDash.Native;

public partial class MainWindow : Window
{
    public ObservableCollection<GameEntry> Games { get; } = [];
    readonly List<GameEntry> allGames = [];
    readonly AppSettings cfg;
    readonly GameServices services = new();
    CancellationTokenSource? scanToken;
    SpeechRecognitionEngine? speech;
    bool scanning;
    bool fullscreen;
    public MainWindow()
    {
        cfg = SettingsStore.Load();
        DataContext=this;
        InitializeComponent(); DarkChrome.Apply(this);
        Loaded += async (_,_) => { if(!File.Exists(Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData),"JuiceDashNative","disable-auto-update"))) new UpdateWindow(true){Owner=this}.ShowDialog(); if(Application.Current.MainWindow==this && IsLoaded) await RefreshAsync(); };
        Closed += (_,_) => {scanToken?.Cancel();speech?.Dispose();};
        Title="Juice Dash 0.4 Beta";
    }
    GameEntry? Selected => GameList.SelectedItem as GameEntry;
    void SetStatus(string status) => StatusText.Text=status;
    async Task RefreshAsync()
    {
        if(scanning)return;
        scanning=true;
        SetStatus("Procurando jogos...");
        scanToken?.Cancel();scanToken=new CancellationTokenSource();
        try
        {
            var found=await GameScanner.ScanAsync(cfg,scanToken.Token);
            allGames.Clear();allGames.AddRange(found);
            RenderGames();
            SetStatus(found.Count+" jogos encontrados."); if(cfg.LookUpOnline){foreach(var game in found.Where(g=>string.IsNullOrEmpty(g.CoverUrl))){if(scanToken.IsCancellationRequested)break;try{await services.PopulateAsync(game,cfg,scanToken.Token);SettingsStore.Remember(game,cfg);if(Selected==game)GameList_SelectionChanged(GameList,new SelectionChangedEventArgs(Selector.SelectionChangedEvent,new object[0],new object[0]));}catch(Exception){}}}
        }
        catch(Exception ex){SetStatus("Erro na busca: "+ex.Message);}
        finally{scanning=false;}
    }
    void RenderGames()
    {
        string previous=Selected?.Id??"";
        var query=SearchBox?.Text?.Trim()??"";
        Games.Clear();
        foreach(var g in allGames.Where(g=>g.Name.Contains(query,StringComparison.CurrentCultureIgnoreCase)))
            Games.Add(g);
        GameList.SelectedItem=Games.FirstOrDefault(g=>g.Id==previous)??Games.FirstOrDefault();
        CountText.Text=Games.Count+" jogos";
        if(Games.Count==0) ShowEmpty();
    }
    void ShowEmpty()
    {
        GameTitle.Text="Sua biblioteca";GameOrigin.Text="Juice Dash";
        GameDetails.Text="Adicione pastas ou use a busca automÃ¡tica.";
        GameDescription.Text="Navegue pela coleÃ§Ã£o com mouse, teclado ou controle compatÃ­vel.";
        HeroImage.Source=null;
    }
    void GameList_SelectionChanged(object sender,SelectionChangedEventArgs e)
    {
        var g=Selected;if(g==null){ShowEmpty();return;}
        GameTitle.Text=g.Name;
        GameOrigin.Text=g.Store;
        GameDetails.Text=string.Join("  â€¢  ",new[]{g.ReleaseYear,g.Genre,
            string.IsNullOrEmpty(g.Metacritic)?"":"Metacritic "+g.Metacritic,
            string.IsNullOrEmpty(g.Imdb)?"":"IMDb "+g.Imdb}.Where(x=>!string.IsNullOrWhiteSpace(x)));
        GameDescription.Text=string.IsNullOrEmpty(g.Description)?"Selecione Jogar para iniciar este tÃ­tulo.":g.Description;
        var image=allGames.FirstOrDefault(x=>x.Id==cfg.BackgroundGameId)??g;
        HeroImage.Source=TryImage(image.HeroUrl);
    }
    static BitmapImage? TryImage(string source)
    {
        if(!Uri.TryCreate(source,UriKind.Absolute,out var uri))return null;
        if(uri.Scheme!="https"&&uri.Scheme!="file")return null;
        try{var bitmap=new BitmapImage();bitmap.BeginInit();bitmap.UriSource=uri;bitmap.CacheOption=BitmapCacheOption.OnLoad;bitmap.EndInit();return bitmap;}
        catch{return null;}
    }
    void HeroImage_Failed(object sender,ExceptionRoutedEventArgs e){HeroImage.Source=null;}
    void Play_Click(object sender,RoutedEventArgs e)=>PlaySelected();
    void PlaySelected()
    {
        if(Selected is not {} game)return;
        try
        {
            var target=game.Target;
            // Ask before launching a newly detected local executable.
            if(game.Store is "Pasta" or "Atalho" or "Manual")
            {
                if(MessageBox.Show("Deseja abrir este arquivo?\n"+target,"Confirmar jogo",
                    MessageBoxButton.YesNo,MessageBoxImage.Question)!=MessageBoxResult.Yes)return;
            }
            GameScanner.Launch(game);
            SetStatus("Iniciando "+game.Name);
        }
        catch(Exception ex){MessageBox.Show(ex.Message,"Falha ao iniciar",MessageBoxButton.OK,MessageBoxImage.Warning);}
    }
    void Favorite_Click(object sender,RoutedEventArgs e)
    {
        if(Selected is not {} g)return;
        g.Favorite=!g.Favorite;
        SettingsStore.Remember(g,cfg);
        SetStatus(g.Favorite?"Adicionado aos favoritos":"Removido dos favoritos");
    }
    void Details_Click(object sender,RoutedEventArgs e)
    {
        if(Selected is not {} g)return;
        MessageBox.Show("Jogo: "+g.Name+"\nOrigem: "+g.Store+"\nLocal: "+g.Target+
            "\nAno: "+g.ReleaseYear+"\nGÃªnero: "+g.Genre+
            "\nMetacritic: "+g.Metacritic+"\nIMDb: "+g.Imdb+"\n\n"+g.Description,
            "Detalhes do jogo",MessageBoxButton.OK,MessageBoxImage.Information);
    }
    async void Metadata_Click(object sender,RoutedEventArgs e)
    {
        if(Selected is not {} g)return;
        SetStatus("Consultando metadados: "+g.Name);
        try
        {
            await services.PopulateAsync(g,cfg);
            SettingsStore.Remember(g,cfg);
            GameList_SelectionChanged(GameList,new SelectionChangedEventArgs(Selector.SelectionChangedEvent,new object[0],new object[0]));
            SetStatus("InformaÃ§Ãµes atualizadas.");
        }
        catch(Exception ex){SetStatus("Consulta indisponÃ­vel: "+ex.Message);}
    }
    async void Scan_Click(object sender,RoutedEventArgs e)=>await RefreshAsync();
    async void Folder_Click(object sender,RoutedEventArgs e)
    {
        var dialog=new Microsoft.Win32.OpenFolderDialog{Title="Selecione a pasta de jogos"};
        if(dialog.ShowDialog()!=true)return;
        if(!cfg.ScanFolders.Contains(dialog.FolderName,StringComparer.OrdinalIgnoreCase))
            cfg.ScanFolders.Add(dialog.FolderName);
        SettingsStore.Save(cfg);await RefreshAsync();
    }
    void Settings_Click(object sender,RoutedEventArgs e)
    {
        var win=new SettingsWindow(cfg){Owner=this};
        if(win.ShowDialog()==true)
        {
            SettingsStore.Save(cfg);
            SetStatus("ConfiguraÃ§Ãµes salvas.");
            GameList_SelectionChanged(GameList,new SelectionChangedEventArgs(Selector.SelectionChangedEvent,new object[0],new object[0]));
        }
    }
    void Fullscreen_Click(object sender,RoutedEventArgs e)
    {
        fullscreen=!fullscreen;
        WindowStyle=fullscreen?WindowStyle.None:WindowStyle.SingleBorderWindow;
        WindowState=fullscreen?WindowState.Maximized:WindowState.Normal;
    }
    void Home_Click(object sender,RoutedEventArgs e){SearchBox.Text="";GameList.SelectedIndex=0;}
    void Library_Click(object sender,RoutedEventArgs e){SearchBox.Focus();}
    void SearchBox_TextChanged(object sender,TextChangedEventArgs e){if(GameList!=null)RenderGames();}
    void CommandBox_KeyDown(object sender,KeyEventArgs e){if(e.Key==Key.Enter){e.Handled=true;_ = RunCommandAsync(CommandBox.Text);}}
    async void Command_Click(object sender,RoutedEventArgs e)=>await RunCommandAsync(CommandBox.Text);
    async Task RunCommandAsync(string text)
    {
        if(string.IsNullOrWhiteSpace(text))return;
        var lower=text.Trim().ToLowerInvariant();
        if(lower is "escanear" or "buscar jogos" or "atualizar biblioteca"){await RefreshAsync();return;}
        if(lower.StartsWith("buscar ")||lower.StartsWith("pesquisar "))
        {SearchBox.Text=text[(text.IndexOf(' ')+1)..];return;}
        var game=allGames.OrderByDescending(g=>g.Name.Length).FirstOrDefault(g=>lower.Contains(g.Name.ToLowerInvariant()));
        if(lower.StartsWith("abra ")||lower.StartsWith("abrir ")||lower.StartsWith("inicie "))
        {
            if(game!=null){GameList.SelectedItem=Games.FirstOrDefault(x=>x.Id==game.Id);PlaySelected();}
            else SetStatus("NÃ£o encontrei esse jogo.");
            return;
        }
        if(lower.Contains("fundo") && game!=null)
        {
            cfg.BackgroundGameId=game.Id;SettingsStore.Save(cfg);
            GameList_SelectionChanged(GameList,new SelectionChangedEventArgs(Selector.SelectionChangedEvent,new object[0],new object[0]));
            SetStatus("Fundo alterado para "+game.Name);return;
        }
        if(lower.Contains("atualiza")&&lower.Contains("versÃ£o")){await CheckUpdateAsync();return;}
        SetStatus("Interpretando comando pela OpenAI...");
        try
        {
            string output=await services.InterpretAsync(text,cfg,allGames);
            using var result=JsonDocument.Parse(output);
            var root=result.RootElement;
            string Get(string key)=>root.TryGetProperty(key,out var v)?v.GetString()??"":"";
            var action=Get("action");var id=Get("gameId");var value=Get("value");
            var match=allGames.FirstOrDefault(g=>g.Id==id);
            if(action=="launch"&&match!=null)
            {GameList.SelectedItem=Games.FirstOrDefault(x=>x.Id==match.Id);PlaySelected();}
            else if(action=="background"&&match!=null)
            {cfg.BackgroundGameId=match.Id;SettingsStore.Save(cfg);GameList_SelectionChanged(GameList,new SelectionChangedEventArgs(Selector.SelectionChangedEvent,new object[0],new object[0]));}
            else if(action=="search")SearchBox.Text=value;
            else if(action=="scan")await RefreshAsync();
            else if(action=="theme"&&new[]{"Midnight","Ocean","Crimson"}.Contains(value))
            {cfg.Theme=value;SettingsStore.Save(cfg);SetStatus("Tema alterado para "+value);}
            else SetStatus(Get("message"));
        }
        catch(Exception ex){SetStatus("Comando nÃ£o processado: "+ex.Message);}
    }
    async Task CheckUpdateAsync()
    {
        try{MessageBox.Show(await services.LatestReleaseAsync(),"AtualizaÃ§Ãµes do GitHub");}
        catch(Exception ex){SetStatus("NÃ£o foi possÃ­vel verificar: "+ex.Message);}
    }
    void Voice_Click(object sender,RoutedEventArgs e)
    {
        try
        {
            if(speech!=null){speech.RecognizeAsyncCancel();speech.Dispose();speech=null;SetStatus("Microfone desligado.");return;}
            speech=new SpeechRecognitionEngine(CultureInfo.GetCultureInfo("pt-BR"));
            speech.SetInputToDefaultAudioDevice();
            var grammar=new DictationGrammar();speech.LoadGrammar(grammar);
            speech.SpeechRecognized+=async (_,args)=>
            {
                if(args.Result.Confidence<.58)return;
                await Dispatcher.InvokeAsync(()=>CommandBox.Text=args.Result.Text);
                await Dispatcher.InvokeAsync(async()=>await RunCommandAsync(args.Result.Text));
            };
            speech.RecognizeAsync(RecognizeMode.Multiple);
            SetStatus("Microfone ligado. Diga um comando.");
        }
        catch(Exception ex){speech?.Dispose();speech=null;SetStatus("Reconhecimento de voz indisponÃ­vel: "+ex.Message);}
    }
    void Window_KeyDown(object sender,KeyEventArgs e)
    {
        if(e.Key==Key.F11){Fullscreen_Click(sender,new RoutedEventArgs());e.Handled=true;}
        if(e.Key==Key.Escape && fullscreen){Fullscreen_Click(sender,new RoutedEventArgs());e.Handled=true;}
        if(e.Key==Key.F5){_ = RefreshAsync();e.Handled=true;}
        if(e.Key==Key.Enter && !CommandBox.IsKeyboardFocusWithin && !SearchBox.IsKeyboardFocusWithin){PlaySelected();e.Handled=true;}
        if(e.Key==Key.Right && !CommandBox.IsKeyboardFocusWithin && !SearchBox.IsKeyboardFocusWithin)
        {GameList.SelectedIndex=Math.Min(Games.Count-1,GameList.SelectedIndex+1);e.Handled=true;}
        if(e.Key==Key.Left && !CommandBox.IsKeyboardFocusWithin && !SearchBox.IsKeyboardFocusWithin)
        {GameList.SelectedIndex=Math.Max(0,GameList.SelectedIndex-1);e.Handled=true;}
    }
}
