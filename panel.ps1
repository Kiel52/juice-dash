$mutex=New-Object Threading.Mutex($false,'Local\JuiceDashOverlay');if(!$mutex.WaitOne(0)){exit}
$parentJuice = Get-Process -Name JuiceDash-Single -ErrorAction SilentlyContinue | Select-Object -First 1
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public class JuiceKeys {
[DllImport("user32.dll")] public static extern bool ReleaseCapture();
[DllImport("user32.dll")] public static extern IntPtr SendMessage(IntPtr h,int m,IntPtr w,IntPtr l);
[DllImport("user32.dll")] public static extern void keybd_event(byte key, byte scan, uint flags, UIntPtr extra);
[DllImport("user32.dll")] public static extern short GetAsyncKeyState(int key);
}
'@
$root=Join-Path $env:APPDATA 'JuiceDash'
$shots=Join-Path ([Environment]::GetFolderPath('MyPictures')) 'JuiceDash'
New-Item -ItemType Directory -Force $shots | Out-Null
$f=New-Object Windows.Forms.Form
$f.Text='Juice Dash Overlay';$f.Size=New-Object Drawing.Size(460,460);$f.FormBorderStyle='None';$f.TopMost=$true;$f.BackColor=[Drawing.Color]::FromArgb(24,29,33);$f.ForeColor=[Drawing.Color]::White;$f.StartPosition='CenterScreen'
$flow=New-Object Windows.Forms.FlowLayoutPanel;$flow.Dock='Fill';$flow.FlowDirection='TopDown';$flow.WrapContents=$false;$flow.Padding=New-Object Windows.Forms.Padding(14);$f.Controls.Add($flow);$f.Font=New-Object Drawing.Font('Segoe UI',11);$drag={param($sender,$e);if($e.Button -eq 'Left'){[void][JuiceKeys]::ReleaseCapture();[void][JuiceKeys]::SendMessage($f.Handle,161,[IntPtr]2,[IntPtr]::Zero)}};$flow.Add_MouseDown($drag);$f.Add_MouseDown($drag);$shape=New-Object Drawing.Drawing2D.GraphicsPath;$shape.AddArc(0,0,28,28,180,90);$shape.AddArc(($f.Width-28),0,28,28,270,90);$shape.AddArc(($f.Width-28),($f.Height-28),28,28,0,90);$shape.AddArc(0,($f.Height-28),28,28,90,90);$shape.CloseFigure();$f.Region=New-Object Drawing.Region($shape)
function Button($name,$action){$b=New-Object Windows.Forms.Button;$b.Text=$name;$b.Width=400;$b.Height=38;$b.FlatStyle='Flat';$b.FlatAppearance.BorderSize=0;$b.BackColor=[Drawing.Color]::FromArgb(39,48,53);$b.ForeColor=[Drawing.Color]::Aquamarine;$b.Font=New-Object Drawing.Font('Segoe UI',11);$b.FlatAppearance.MouseOverBackColor=[Drawing.Color]::FromArgb(52,83,74);$b.FlatAppearance.MouseDownBackColor=[Drawing.Color]::FromArgb(63,105,89);$b.Add_Click($action);$flow.Controls.Add($b)}
function Label($name){$l=New-Object Windows.Forms.Label;$l.Text=$name;$l.Width=400;$l.Height=28;$l.Font=New-Object Drawing.Font('Segoe UI',11,[Drawing.FontStyle]::Bold);$l.Add_MouseDown($drag);$flow.Controls.Add($l)}
Label 'JUICE DASH  |  Alt + F2';Button 'Fechar painel' {$f.Hide()}
$captureAction={
if($script:capturing){return};$script:capturing=$true
$f.Hide();$widget.Hide();Start-Sleep -Milliseconds 400
$ok=$false
try{$bounds=[Windows.Forms.Screen]::PrimaryScreen.Bounds;$bmp=New-Object Drawing.Bitmap($bounds.Width,$bounds.Height);$g=[Drawing.Graphics]::FromImage($bmp);try{$g.CopyFromScreen($bounds.Location,[Drawing.Point]::Empty,$bounds.Size);$bmp.Save((Join-Path $shots ((Get-Date -Format 'yyyyMMdd-HHmmss-fff')+'.png')),[Drawing.Imaging.ImageFormat]::Png);$ok=$true}finally{$g.Dispose();$bmp.Dispose()}}catch{}finally{$script:capturing=$false}
$toast=New-Object Windows.Forms.Form;$toast.FormBorderStyle='None';$toast.ShowInTaskbar=$false;$toast.TopMost=$true;$toast.Size=New-Object Drawing.Size(360,75);$toast.BackColor=$f.BackColor;$toast.StartPosition='Manual'
$area=[Windows.Forms.Screen]::PrimaryScreen.WorkingArea;$toast.Location=New-Object Drawing.Point(($area.Right-375),($area.Bottom-90))
$msg=New-Object Windows.Forms.Label;$msg.Dock='Fill';$msg.TextAlign='MiddleCenter';$msg.ForeColor=[Drawing.Color]::White;$msg.Font=New-Object Drawing.Font('Segoe UI',12);$msg.Text=if($ok){'Captura de tela realizada'}else{'Falha ao realizar captura'};$toast.Controls.Add($msg)
$toast.Show();$t=New-Object Windows.Forms.Timer;$t.Interval=3000;$t.Tag=$toast;$t.Add_Tick({param($sender,$e);$sender.Stop();$sender.Tag.Close();$sender.Dispose()});$t.Start()
}
Button 'Screenshot (F8)' $captureAction
Button 'Abrir pasta de screenshots' {Start-Process explorer.exe $shots}
function MediaKey([byte]$k){[JuiceKeys]::keybd_event($k,0,0,[UIntPtr]::Zero);[JuiceKeys]::keybd_event($k,0,2,[UIntPtr]::Zero)}
Button 'Abrir Spotify' {Start-Process 'spotify:'}
Button 'Spotify / midia: reproduzir ou pausar' {MediaKey 179}
Button 'Faixa anterior' {MediaKey 177}
Button 'Proxima faixa' {MediaKey 176}
Label 'FPS: medicao real ainda nao integrada'
$enabled=New-Object Windows.Forms.CheckBox;$enabled.Text='Exibir widget de musica';$enabled.Width=370;$flow.Controls.Add($enabled)
$pos=New-Object Windows.Forms.ComboBox;$pos.DropDownStyle='DropDownList';[void]$pos.Items.AddRange(@('Superior direito','Superior esquerdo','Inferior direito','Inferior esquerdo'));$pos.SelectedIndex=0;$flow.Controls.Add($pos)
$widget=New-Object Windows.Forms.Form;$widget.FormBorderStyle='None';$widget.TopMost=$true;$widget.ShowInTaskbar=$false;$widget.Size=New-Object Drawing.Size(300,48);$widget.BackColor=$f.BackColor
$wl=New-Object Windows.Forms.Label;$wl.Dock='Fill';$wl.ForeColor=[Drawing.Color]::Aquamarine;$widget.Controls.Add($wl);$wl.Dock='Top';$wl.Height=24;$widget.Height=80;$controls=New-Object Windows.Forms.FlowLayoutPanel;$controls.Dock='Bottom';$controls.Height=40;$widget.Controls.Add($controls);foreach($pair in @(@('Anterior',177),@('Play/Pause',179),@('Proxima',176))){$b=New-Object Windows.Forms.Button;$b.Text=$pair[0];$b.Width=90;$b.Tag=$pair[1];$b.ForeColor=[Drawing.Color]::White;$b.Add_Click({param($sender,$e);MediaKey ([byte]$sender.Tag)});$controls.Controls.Add($b)}
$timer=New-Object Windows.Forms.Timer;$timer.Interval=150
$script:held=$true
$script:shotHeld=$false
$timer.Add_Tick({
$shotDown=([JuiceKeys]::GetAsyncKeyState(119) -band 32768) -ne 0;if($shotDown -and !$script:shotHeld){$script:shotHeld=$true;& $captureAction};$script:shotHeld=$shotDown
if($parentJuice -and $parentJuice.HasExited){[Windows.Forms.Application]::ExitThread();return}
$down=(([JuiceKeys]::GetAsyncKeyState(18) -band 32768) -ne 0) -and (([JuiceKeys]::GetAsyncKeyState(113) -band 32768) -ne 0)
if($down -and !$script:held){if($f.Visible){$f.Hide()}else{$f.Show();$f.Activate()}};$script:held=$down
if($enabled.Checked){$a=[Windows.Forms.Screen]::PrimaryScreen.WorkingArea;$x=if($pos.SelectedIndex -in 0,2){$a.Right-310}else{$a.Left+10};$y=if($pos.SelectedIndex -in 0,1){$a.Top+10}else{$a.Bottom-90};$widget.Location=New-Object Drawing.Point($x,$y);$wl.Text='Juice Dash | '+((Get-Process Spotify -ErrorAction SilentlyContinue | Where-Object MainWindowTitle | Select-Object -First 1).MainWindowTitle);if(!$widget.Visible){$widget.Show()}}else{$widget.Hide()}
})
$f.Add_FormClosing({param($sender,$e);$e.Cancel=$true;$f.Hide()})
$timer.Start();$f.Show();[Windows.Forms.Application]::Run()
