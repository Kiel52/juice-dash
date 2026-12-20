$ErrorActionPreference='SilentlyContinue'
$games = New-Object System.Collections.ArrayList
function AddGame($name,$store,$target,$steam,$file) {
 if($name -and $target){
 [void]$games.Add(@{Name=$name;Store=$store;Target=$target;Steam=$steam;File=$file})
 }
}
$base=(Get-ItemProperty 'HKCU:\Software\Valve\Steam').SteamPath
if(!$base){$base="${env:ProgramFiles(x86)}\Steam"}
$folders=@($base)
$libs=Get-Content -LiteralPath "$base\steamapps\libraryfolders.vdf" -Raw
foreach($match in [regex]::Matches([string]$libs,'"path"\s*"([^"]+)"')){
 $folders+=$match.Groups[1].Value.Replace('\\','\')
}
foreach($dir in ($folders|Sort-Object -Unique)){
 foreach($item in (Get-ChildItem -LiteralPath "$dir\steamapps" -Filter 'appmanifest_*.acf')){
  $data=Get-Content -LiteralPath $item.FullName -Raw -Encoding UTF8
  if($data -match '"appid"\s*"(\d+)"'){
   $id=$Matches[1]
   if($id -ne '228980' -and $data -match '"StateFlags"\s*"(\d+)"' -and ([int]$Matches[1] -band 4) -and $data -match '"name"\s*"([^"]+)"'){
    AddGame $Matches[1] Steam "steam://rungameid/$id" $id
   }
  }
 }
}
foreach($item in (Get-ChildItem -LiteralPath "$env:ProgramData\Epic\EpicGamesLauncher\Data\Manifests" -Filter '*.item')){
 $game=Get-Content -LiteralPath $item.FullName -Raw -Encoding UTF8|ConvertFrom-Json
 if($game.LaunchExecutable -and !$game.bIsIncompleteInstall -and (Test-Path -LiteralPath $game.InstallLocation) -and $game.AppName -match '^[\w.-]+$'){
  AddGame $game.DisplayName 'Epic Games' "com.epicgames.launcher://apps/$($game.AppName)?action=launch&silent=true" '' ($game.InstallLocation+'\'+$game.LaunchExecutable)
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
$roots=@{}
foreach($drive in (Get-PSDrive -PSProvider FileSystem)){
 if($drive.Root -match '^[A-Z]:\\$'){
 foreach($folder in @('Games','Jogos','GOG Games','EA Games','Ubisoft Games','Battle.net Games','Riot Games')){
 $roots[($drive.Root+$folder)]=$folder
 }
 }
}
$roots["$env:ProgramFiles\EA Games"]='EA'
$roots["${env:ProgramFiles(x86)}\Origin Games"]='Origin'
$roots["${env:ProgramFiles(x86)}\Ubisoft\Ubisoft Game Launcher\games"]='Ubisoft'
foreach($root in $roots.Keys){
 foreach($dir in (Get-ChildItem -LiteralPath $root -Directory)){
 if($dir.Attributes -band [IO.FileAttributes]::ReparsePoint){continue}
 $candidate=Get-ChildItem -LiteralPath $dir.FullName -File -Filter '*.exe' | Where-Object {
 $_.Name -notmatch 'unins|setup|install|redist|crash|helper|anticheat|update|repair|config|support|benchmark|report|vcredist'
 } | Sort-Object Length -Descending | Select-Object -First 1
 if($candidate){
 AddGame $dir.Name 'Detectado' $candidate.FullName '' $candidate.FullName
 }
 }
}
ConvertTo-Json -InputObject @($games) -Compress
