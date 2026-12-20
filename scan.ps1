$ErrorActionPreference='SilentlyContinue'
$games = New-Object System.Collections.ArrayList
function AddGame($name,$store,$target,$steam,$file) {
 if($name -and $target){
 [void]$games.Add(@{Name=$name;Store=$store;Target=$target;Steam=$steam;File=$file})
 }
}
foreach($entry in (Get-ChildItem 'HKLM:\SOFTWARE\WOW6432Node\GOG.com\Games','HKLM:\SOFTWARE\GOG.com\Games')){
 $game=Get-ItemProperty $entry.PSPath
 if($game.exe -like '*.exe' -and (Test-Path -LiteralPath $game.exe)){
  AddGame $game.gameName GOG $game.exe '' $game.exe
 }
}
$apps=Get-StartApps
foreach($pkg in (Get-AppxPackage)){
 if($pkg.IsFramework -or $pkg.IsResourcePackage){continue}
 if((Test-Path -LiteralPath "$($pkg.InstallLocation)\MicrosoftGame.config") -or $pkg.Name -match 'Microsoft\.(Minecraft|SolitaireCollection)'){
  foreach($app in ($apps|Where-Object {$_.AppID.StartsWith($pkg.PackageFamilyName+'!')})){
   AddGame $app.Name Xbox ('shell:AppsFolder\'+$app.AppID) ''
  }
 }
}
# Installed games outside common folders, including shortcuts with a
# game-specific category. Read shortcut targets without invoking them.
$paths=@('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*','HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*','HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*')
foreach($app in (Get-ItemProperty -Path $paths)){
 if(!$app.DisplayName -or $app.PSChildName -like 'Steam App *'){continue}
 $icon=([string]$app.DisplayIcon -replace ',[-0-9]+$','').Trim('"')
 if($icon -notmatch '^[a-z]:\\.+\.exe$' -or $icon -match 'unins|setup|update|installer|launcher|helper|crash'){continue}
 $dir=Split-Path -LiteralPath $icon
 if($app.Publisher -match 'Ubisoft|Bethesda|Capcom|Bandai Namco|Electronic Arts|Square Enix|Rockstar Games|CD Projekt|Warner Bros. Games|Sega|2K Games|Activision|Blizzard|Konami' -or $dir -match '\\(games|jogos|pc games|gog games)\\' -or (Test-Path -LiteralPath "$dir\UnityPlayer.dll") -or (Test-Path -LiteralPath "$dir\steam_api64.dll")){
 if(Test-Path -LiteralPath $icon -PathType Leaf){AddGame $app.DisplayName 'Detectado' $icon '' $icon}
 }
}
$ws=New-Object -ComObject WScript.Shell
foreach($location in @('DesktopDirectory','CommonDesktopDirectory','Programs','CommonPrograms')){
 $root=[Environment]::GetFolderPath($location)
 if(!$root){continue}
 foreach($link in (Get-ChildItem -LiteralPath $root -File -Filter '*.lnk' -Recurse:($location -like '*Programs'))){
 $shortcut=$ws.CreateShortcut($link.FullName)
 $path=$shortcut.TargetPath
 if($path -notmatch '^[a-z]:\\.+\.exe$' -or $shortcut.Arguments -or $path -match 'unins|setup|update|installer|helper|crash'){continue}
 $dir=Split-Path -LiteralPath $path
 if($link.FullName -match '\\(games|jogos)\\' -or $dir -match '\\(games|jogos|pc games|gog games)\\|\\Binaries\\Win(32|64)' -or (Test-Path -LiteralPath "$dir\UnityPlayer.dll") -or (Test-Path -LiteralPath "$dir\steam_api64.dll")){
 if(Test-Path -LiteralPath $path -PathType Leaf){AddGame $link.BaseName 'Detectado' $path '' $path}
 }
 }
}
ConvertTo-Json -InputObject @($games) -Compress
