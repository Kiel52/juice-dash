using System.Windows;

namespace JuiceDash.Native;

public partial class App : Application
{
    protected override void OnStartup(StartupEventArgs e)
    {
        base.OnStartup(e);
        DispatcherUnhandledException += (_, args) =>
        {
            MessageBox.Show("O Juice Dash encontrou um erro: " + args.Exception.Message,
                "Juice Dash", MessageBoxButton.OK, MessageBoxImage.Error);
            args.Handled = true;
        };
    }
}
