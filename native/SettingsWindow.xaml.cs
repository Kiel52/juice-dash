using System.Diagnostics;
using System.Windows;
using System.Windows.Controls;

namespace JuiceDash.Native;

public partial class SettingsWindow : Window
{
    readonly AppSettings settings;
    public SettingsWindow(AppSettings settings)
    {
        this.settings=settings;
        InitializeComponent(); DarkChrome.Apply(this);
        ThemeBox.SelectedIndex=Math.Max(0,new[]{"Midnight","Ocean","Crimson"}.ToList().IndexOf(settings.Theme));
        OnlineBox.IsChecked=settings.LookUpOnline;
        AiScanBox.IsChecked=settings.UseAiClassification;
        FolderList.ItemsSource=settings.ScanFolders;
        OpenAiBox.Password=SettingsStore.Decrypt(settings.ApiKeyProtected);
        OmdbBox.Password=SettingsStore.Decrypt(settings.OmdbKeyProtected);
    }
    void RemoveFolder_Click(object sender,RoutedEventArgs e)
    {
        if(FolderList.SelectedItem is string path)
        {
            settings.ScanFolders.Remove(path);
            FolderList.Items.Refresh();
        }
    }
    void Github_Click(object sender,RoutedEventArgs e)=>new UpdateWindow{Owner=this}.ShowDialog();
    void Save_Click(object sender,RoutedEventArgs e)
    {
        settings.Theme=new[]{"Midnight","Ocean","Crimson"}[ThemeBox.SelectedIndex<0?0:ThemeBox.SelectedIndex];
        settings.LookUpOnline=OnlineBox.IsChecked==true;
        settings.UseAiClassification=AiScanBox.IsChecked==true;
        settings.ApiKeyProtected=SettingsStore.Encrypt(OpenAiBox.Password);
        settings.OmdbKeyProtected=SettingsStore.Encrypt(OmdbBox.Password);
        DialogResult=true;
    }
}
