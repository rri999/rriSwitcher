$ErrorActionPreference='Stop'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes,WindowsBase,System.Drawing
$qa=New-Item -Path (Join-Path $PSScriptRoot ('test-fenetre-'+[guid]::NewGuid().ToString('N'))) -ItemType Directory
$local=Join-Path $qa 'Local'
$store=New-Item -ItemType Directory -Force (Join-Path $local 'RelaisEpic\Profils\TcNo Account Switcher')
$stub=Join-Path $qa 'RelaisTestLauncher.exe'
$src=Join-Path $qa 'demo.cs'
[IO.File]::WriteAllText($src,'class Demo { static void Main() { } }')
& "$env:WINDIR\Microsoft.NET\Framework64\v4.0.30319\csc.exe" /nologo /target:winexe "/out:$stub" $src
if ($LASTEXITCODE) {throw 'Compilation du lanceur fictif'}
$active=Join-Path $qa 'joueur.txt'
$a=[guid]::NewGuid().ToString('N')
$b=[guid]::NewGuid().ToString('N')
$files=@{};$files[$active]='joueur.txt'
$des=@{Identifiers=@('eg');ExeLocationDefault=$stub;ExesToEnd=@('RelaisTestLauncher.exe');UniqueIdFile=$active;UniqueIdMethod='CREATE_ID_FILE';LoginFiles=$files;PathListToClear=@('SAME_AS_LOGIN_FILES');AllFilesRequired=$true}
[IO.File]::WriteAllText((Join-Path $store 'Platforms.custom.json'),(@{Platforms=@{'Epic Games'=$des}} | ConvertTo-Json -Depth 9))
[IO.File]::WriteAllText($active,$a)
$prod=Join-Path $PSScriptRoot 'rriSwitcher.exe'
$psi=[Diagnostics.ProcessStartInfo]::new($prod)
$psi.UseShellExecute=$false
$psi.EnvironmentVariables['LOCALAPPDATA']=$local
$psi.EnvironmentVariables['APPDATA']=(New-Item -Path (Join-Path $qa 'Roaming') -ItemType Directory).FullName
$psi.EnvironmentVariables['WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS']='--force-renderer-accessibility --disable-background-networking'
$psi.Arguments='-tray'
$proc=[Diagnostics.Process]::Start($psi)
$tree=[Windows.Automation.TreeScope]::Descendants
function Find([string]$name) {
    $cond=[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::NameProperty,$name)
    $rootEl.FindFirst($tree,$cond)
}
function Until([scriptblock]$fn,[string]$label) {
    $timer=[Diagnostics.Stopwatch]::StartNew()
    do {
        $result=& $fn
        if ($result) {return $result}
        Start-Sleep -Milliseconds 150
    } while ($timer.Elapsed.TotalSeconds -lt 18)
    throw "Échec du test : $label"
}
function Click([string]$name) {
    $el=Until {$item=Find $name; if($item -and $item.Current.IsEnabled){$item}} $name
    if ($name -in 'Développer la barre','Réduire la barre') {
        $pattern=$el.GetCurrentPattern([Windows.Automation.ExpandCollapsePattern]::Pattern)
        if ($name -eq 'Développer la barre') {$pattern.Expand()} else {$pattern.Collapse()}
    } else {$el.GetCurrentPattern([Windows.Automation.InvokePattern]::Pattern).Invoke()}
}
function Save([string]$name) {
    Click 'Enregistrer le compte connecté'
    Start-Sleep -Milliseconds 350
    $field=Until {
       $cond=[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::ControlTypeProperty,[Windows.Automation.ControlType]::Edit)
       $rootEl.FindAll($tree,$cond) | Where-Object {!$_.Current.IsOffscreen -and $_.Current.Name -eq 'Nom du compte'} | Select-Object -First 1
    } 'champ du nom'
    $field.GetCurrentPattern([Windows.Automation.ValuePattern]::Pattern).SetValue($name)
    Click 'Enregistrer'
    $null=Until {Find ('Compte « '+$name+' » enregistré.')} "enregistrement de $name"
}
function Switch-To([string]$name,[string]$id) {
    $cond=[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::ControlTypeProperty,[Windows.Automation.ControlType]::Button)
    $button=Until {$rootEl.FindAll($tree,$cond)|Where-Object {$_.Current.Name -eq ("Utiliser "+$name)}|Select-Object -First 1} $name
    $button.GetCurrentPattern([Windows.Automation.InvokePattern]::Pattern).Invoke()
    $null=Until {Find ('Session « '+$name+' » restaurée.')} "bascule vers $name"
    if ([IO.File]::ReadAllText($active).Trim() -ne $id) {throw 'Mauvais compte actif'}
}
try {
    $null=Until {Get-ChildItem -LiteralPath $qa -Recurse -Filter 'TcNo-Acc-Switcher.settings.json' -ErrorAction SilentlyContinue | Where-Object {(Get-Content -Raw -LiteralPath $_.FullName) -match '"relaisView"'}} 'initialisation en arrière-plan'
    $proc.Refresh()
    if ($proc.HasExited -or $proc.MainWindowHandle -ne 0) {throw 'Fenêtre visible au démarrage en mode tray.'}
    $silent=[Diagnostics.Process]::Start($psi)
    try {if (!$silent.WaitForExit(6000)) {throw 'Seconde instance tray encore active.'}} finally {$silent.Dispose()}
    $proc.Refresh()
    if ($proc.MainWindowHandle -ne 0) {throw 'Le deuxième lancement tray affiche la fenêtre.'}
    $psi.Arguments=''
    $second=[Diagnostics.Process]::Start($psi)
    try {if (!$second.WaitForExit(6000)) {throw 'Seconde instance normale encore active.'}} finally {$second.Dispose()}
    $handle=Until {$proc.Refresh(); if ($proc.MainWindowHandle -ne 0) {$proc.MainWindowHandle}} 'fenêtre rriSwitcher'
    $rootEl=[Windows.Automation.AutomationElement]::FromHandle($handle)
    $null=Until {Find 'Connecter mon premier compte'} 'accueil illustré'
    Start-Sleep -Milliseconds 900
    Click 'Connecter mon premier compte'
    Start-Sleep -Milliseconds 250
    if (!(Find 'Continuer dans Epic')) {Click 'Connecter mon premier compte'}
    $null=Until {Find 'Continuer dans Epic'} 'connexion depuis accueil'
    Click 'Annuler'
    Start-Sleep -Milliseconds 700
    $metaDir=New-Item -ItemType Directory -Force (Join-Path $local 'com.epicgames.eglv2/auth')
    $meta=Join-Path $metaDir 'auth.json'
    $payload=@{prod=@{account_info=@{account_id=$a;display_name='Nox'}}} | ConvertTo-Json -Depth 4
    [IO.File]::WriteAllText($meta,$payload)
    $null=Until {Find 'Enregistrer ce compte ?'} 'détection automatique'
    Click 'Enregistrer'
    $null=Until {Find 'Nom du compte'} 'confirmation du compte détecté'
    Click 'Enregistrer'
    $null=Until {Find 'Compte « Nox » enregistré.'} 'enregistrement du compte détecté'
    if(Find 'Enregistrer ce compte ?'){throw 'Le compte enregistré est encore proposé.'}
    Remove-Item -LiteralPath $meta
    Click 'Connecter un autre compte';Click 'Continuer dans Epic'
    $null=Until {Find 'Connecte-toi dans Epic, puis reviens ici et enregistre le compte connecté.'} 'ajout du second compte'
    [IO.File]::WriteAllText($active,$b)
    Save 'Mistral'
    Click 'Personnaliser Nox'
    $null=Until {Find 'Choisir une image…'} 'portrait du compte secondaire'
    Click 'Annuler'
    Switch-To 'Nox' $a
    Click 'Personnaliser'
    $null=Until {Find 'Fond du compte'} 'fond du compte actif'
    Click 'Annuler'
    Switch-To 'Mistral' $b
    Write-Output 'OK : enregistrement, ajout et aller-retour depuis les boutons de rriSwitcher.'
    Click 'Connecter un autre compte'
    Click 'Continuer dans Epic'
    $null=Until {Find 'Connecte-toi dans Epic, puis reviens ici et enregistre le compte connecté.'} 'ajout du troisième compte'
    [IO.File]::WriteAllText($active,[guid]::NewGuid().ToString('N'))
    Save 'Sora'
    Switch-To 'Nox' $a
    Click 'Steam'
    $search=Find 'Rechercher un compte'
    $value=$search.GetCurrentPattern([Windows.Automation.ValuePattern]::Pattern)
    $value.SetValue('Mist')
    $null=Until {Find 'Utiliser Mistral'} 'recherche Epic depuis Steam'
    $value.SetValue('introuvable')
    $null=Until {Find 'Aucun résultat'} 'recherche vide'
    $value.SetValue('')
    Click 'Epic Games'
    Click 'Réglages'
    $null=Until {Find 'Thème'} 'réglages'
    Click 'À propos de rriSwitcher'
    $null=Until {Find 'rriSwitcher 3.5.0'} 'version rriSwitcher'
    $null=Until {Find 'Moteur TcNo Account Switcher 4.0.9'} 'version moteur'
    $null=Until {Find 'Télécharger les sources de rriSwitcher'} 'sources locales'
    Click 'Retour aux réglages'
    $null=Until {Find 'Démarrer avec Windows'} 'préférence de démarrage'
    Click 'Fermer'
    Write-Output 'OK : recherche, préférences regroupées et page À propos.'
    Add-Type -ReferencedAssemblies System.Drawing -TypeDefinition @'
using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.Runtime.InteropServices;
public static class CaptureRelais {
    [DllImport("user32")] static extern bool PrintWindow(IntPtr hwnd, IntPtr target, uint flags);
    [DllImport("user32")] static extern bool GetWindowRect(IntPtr hwnd, out Rectangle rect);
    [DllImport("user32", EntryPoint="GetWindowLongW")] static extern int GetWindowLong(IntPtr hwnd, int index);
    [DllImport("user32")] static extern uint GetDpiForWindow(IntPtr hwnd);
    [DllImport("user32")] public static extern IntPtr SetThreadDpiAwarenessContext(IntPtr ctx);
    public static void Save(IntPtr hwnd, string path) {
        Rectangle r;
        if(!GetWindowRect(hwnd,out r)) throw new Exception("Dimensions indisponibles.");
        int style = GetWindowLong(hwnd,-16);
        if ((style & (0x40000 | 0x10000)) != 0) throw new Exception("Redimensionnement ou maximisation activé.");
        double scale = GetDpiForWindow(hwnd) / 96.0;
        if (Math.Abs((r.Width-r.X)*696.0/(r.Height-r.Y)-1050)>3 || (r.Width-r.X)/scale>1421)
            throw new Exception("Dimensions inattendues.");
        using(var image = new Bitmap(r.Width-r.X,r.Height-r.Y,PixelFormat.Format24bppRgb)) {
            using(var paint = Graphics.FromImage(image)) {
                paint.Clear(Color.FromArgb(199,183,214));
                var dc=paint.GetHdc();
                try { if(!PrintWindow(hwnd,dc,2)) throw new Exception("Capture de rriSwitcher impossible."); }
                finally { paint.ReleaseHdc(dc); }
            }
            foreach (int x in new int[]{8,image.Width-9}) foreach(int y in new int[]{8,image.Height-9}) {
                var pixel=image.GetPixel(x,y);
                if(pixel.R<12 || pixel.R>42 || pixel.G<pixel.R || pixel.B<pixel.G)
                    throw new Exception("Fond graphite absent dans un coin.");
            }
            image.Save(path,ImageFormat.Png);
        }
    }
}
'@
    $oldDpi=[CaptureRelais]::SetThreadDpiAwarenessContext([IntPtr](-4))
    try {
      foreach ($state in 'reduite','developpee') {
        if ($state -eq 'developpee') {Click 'Développer la barre'}
        $null=Until {Find 'Fermer rriSwitcher'} 'croix de fermeture'
        Start-Sleep -Milliseconds 500
        [CaptureRelais]::Save($handle,(Join-Path $PSScriptRoot ("apercu-"+$state+".png")))
      }
    } finally {$null=[CaptureRelais]::SetThreadDpiAwarenessContext($oldDpi)}
    Click 'Réduire la barre'
    Click 'Notes de mise à jour'
    $null=Until {Find 'Bandeau de détection des nouveaux comptes Epic, avec enregistrement sur confirmation.'} 'nouvelle note du patch'
    Click 'Fermer'
    Click 'Ajouter une plateforme'
    Click 'Battle.net'
    $null=Until {Find 'Gestion des comptes à venir'} 'ajout de Battle.net'
    Click 'Epic Games'
    Write-Output 'OK : captures, déploiement du volet, notes et ajout de plateforme.'
    Click 'Fermer rriSwitcher'
    if (!$proc.WaitForExit(5000)) {throw 'La croix doit fermer rriSwitcher.'}
    Write-Output 'OK : démarrage masqué, taille adaptative, angles graphite et fermeture depuis la croix.'
} catch {
    if ($rootEl) {$rootEl.FindAll($tree,[Windows.Automation.Condition]::TrueCondition) | ForEach-Object {$_.Current.Name} | Select-Object -First 65 | Write-Output}
    throw
} finally {
    $proc.Refresh();if (!$proc.HasExited) {$null=$proc.CloseMainWindow()}
    $proc.Dispose()
}
