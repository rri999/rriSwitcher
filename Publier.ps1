# rriSwitcher - assistant de publication (ASCII-only to avoid encoding issues).
# Lance-le avec Publier.cmd (double-clic) ou : powershell -ExecutionPolicy Bypass -File Publier.ps1
# Prerequis : Go, et GitHub CLI (https://cli.github.com) connecte avec "gh auth login".
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

# ---------- fichiers ----------
function Get-Utf8([bool]$bom) { New-Object System.Text.UTF8Encoding($bom) }
function Read-Project([string]$rel) {
    $path = Join-Path $PSScriptRoot $rel
    $bytes = [System.IO.File]::ReadAllBytes($path)
    $bom = ($bytes.Length -ge 3 -and $bytes[0] -eq 0xEF -and $bytes[1] -eq 0xBB -and $bytes[2] -eq 0xBF)
    [pscustomobject]@{ Path = $path; Bom = $bom; Text = (Get-Utf8 $false).GetString($bytes, $(if ($bom) { 3 } else { 0 }), $bytes.Length - $(if ($bom) { 3 } else { 0 })) }
}
function Save-Project($file, [string]$text) {
    [System.IO.File]::WriteAllText($file.Path, $text, (Get-Utf8 $file.Bom))
}
function Invoke-Native([string]$exe, [string[]]$arguments, [switch]$Quiet) {
    $old = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        if ($Quiet) { & $exe @arguments *> $null } else { & $exe @arguments | Out-Host }
        return $LASTEXITCODE
    } finally { $ErrorActionPreference = $old }
}

# ---------- etat de depart ----------
$aboutPath = 'internal/relaisui/about.go'
$about = (Read-Project $aboutPath).Text
$m = [regex]::Match($about, 'const Version = "([0-9]+\.[0-9]+\.[0-9]+)"')
if (-not $m.Success) { throw "Version introuvable dans about.go" }
$current = [version]$m.Groups[1].Value
$repoMatch = [regex]::Match($about, 'const UpdateRepository = "([^"]*)"')
if (-not $repoMatch.Success) { throw "UpdateRepository introuvable dans about.go" }

$state = [ordered]@{
    Repo = $repoMatch.Groups[1].Value
    Bump = 0            # 0 patch, 1 mineur, 2 majeur, 3 personnalisee, 4 identique
    Custom = $current.ToString()
    Name = ''
    AppTitle = 'Ameliorations'
    Notes = @()
    NotesRaw = ''
    Prerelease = $false
    Draft = $false
    Check = $true
    Build = $true
    Trial = $false
}
$bumpNames = @('Correctif (patch)', 'Mineure (nouveautes)', 'Majeure (grosse evolution)', 'Version personnalisee', 'Meme version (recompiler)')

function Get-Target {
    switch ($state.Bump) {
        0 { return [version]::new($current.Major, $current.Minor, $current.Build + 1) }
        1 { return [version]::new($current.Major, $current.Minor + 1, 0) }
        2 { return [version]::new($current.Major + 1, 0, 0) }
        3 { $v = $null; if ([version]::TryParse($state.Custom, [ref]$v) -and $v.Build -ge 0 -and $v.Revision -lt 0) { return $v } else { return $null } }
        default { return $current }
    }
}
function Get-ReleaseName {
    $v = Get-Target
    if ($state.Name) { return $state.Name }
    return "rriSwitcher $v"
}
function Show-Flag([bool]$value) { if ($value) { 'Oui' } else { 'Non' } }

# ---------- interface ----------
function Get-Rows {
    $target = Get-Target
    $targetText = if ($target) { $target.ToString() } else { '(invalide : utilise X.Y.Z)' }
    $notesText = if ($state.NotesRaw) { 'texte GitHub (modifiable)' } elseif ($state.Notes.Count -gt 0) { "$($state.Notes.Count) ligne(s)" } else { '(aucune)' }
    $repoText = if ($state.Repo) { $state.Repo } else { '(a renseigner : proprietaire/depot)' }
    @(
        @{ Label = 'Depot GitHub'; Value = $repoText },
        @{ Label = 'Type de version'; Value = $bumpNames[$state.Bump] },
        @{ Label = 'Version a publier'; Value = $targetText },
        @{ Label = 'Nom de la release'; Value = (Get-ReleaseName) },
        @{ Label = 'Titre dans les notes de l''appli'; Value = $state.AppTitle },
        @{ Label = 'Notes de version'; Value = $notesText },
        @{ Label = 'Pre-release (non proposee aux utilisateurs)'; Value = (Show-Flag $state.Prerelease) },
        @{ Label = 'Brouillon (draft)'; Value = (Show-Flag $state.Draft) },
        @{ Label = 'Verifier avant (go vet + tests)'; Value = (Show-Flag $state.Check) },
        @{ Label = 'Compiler rriSwitcher.exe'; Value = (Show-Flag $state.Build) },
        @{ Label = 'Mode essai (compile, ne publie rien)'; Value = (Show-Flag $state.Trial) },
        @{ Label = '>>> PUBLIER'; Value = '' },
        @{ Label = 'Quitter'; Value = '' }
    )
}

function Read-Line([string]$prompt, [string]$default) {
    Write-Host ''
    if ($default) { Write-Host ("Actuel : " + $default) -ForegroundColor DarkGray }
    $answer = Read-Host $prompt
    if ([string]::IsNullOrWhiteSpace($answer)) { return $default }
    return $answer.Trim()
}

function Get-GitHubNotes {
    if (-not $state.Repo) { Write-Host 'Renseigne d''abord le depot GitHub (ligne 1).' -ForegroundColor Yellow; Start-Sleep 2; return }
    if (-not (Get-Command gh -ErrorAction SilentlyContinue)) { Write-Host 'GitHub CLI (gh) introuvable.' -ForegroundColor Yellow; Start-Sleep 2; return }
    $tagName = 'v' + (Get-Target)
    Write-Host ''
    Write-Host ("Demande a GitHub des notes pour " + $tagName + " ...") -ForegroundColor Cyan
    [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
    $old = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $out = & gh api --method POST ("repos/" + $state.Repo + "/releases/generate-notes") -f ("tag_name=" + $tagName) --jq .body 2>&1
        $code = $LASTEXITCODE
    } finally { $ErrorActionPreference = $old }
    if ($code -ne 0) {
        Write-Host 'Impossible de recuperer les notes (depot inexistant, gh non connecte ?) :' -ForegroundColor Yellow
        Write-Host (($out | Out-String).Trim()) -ForegroundColor DarkGray
        Start-Sleep 3
        return
    }
    $text = (($out | ForEach-Object { "$_" }) -join "`n").Trim()
    $tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("relais-notes-" + [guid]::NewGuid().ToString('N') + '.md')
    try {
        [System.IO.File]::WriteAllText($tmp, $text, (Get-Utf8 $true))
        Write-Host ''
        Write-Host '----- Apercu des notes generees par GitHub -----' -ForegroundColor Green
        Write-Host $text
        Write-Host '-------------------------------------------------' -ForegroundColor Green
        Write-Host 'GitHub se base sur les pull requests fusionnees : sans elles, le texte peut etre quasi vide.' -ForegroundColor DarkGray
        $a = (Read-Host 'Entree = garder, "m" = modifier dans le Bloc-notes, "a" = annuler').Trim().ToLower()
        if ($a -eq 'a') { return }
        if ($a -eq 'm') {
            Start-Process notepad.exe -ArgumentList ('"' + $tmp + '"') -Wait
            $text = ([System.IO.File]::ReadAllText($tmp, (Get-Utf8 $false))).Trim()
        }
        $state.NotesRaw = $text
        $items = @()
        foreach ($line in ($text -split "`r?`n")) {
            $mm = [regex]::Match($line, '^\s*[-*]\s+(.*)$')
            if (-not $mm.Success) { continue }
            $item = $mm.Groups[1].Value
            $item = [regex]::Replace($item, '\s+by\s+@\S+\s+in\s+https?://\S+', '')
            $item = [regex]::Replace($item, '\s+in\s+https?://\S+', '').Trim()
            if ($item) { $items += $item }
        }
        $state.Notes = $items
    } finally { Remove-Item -LiteralPath $tmp -ErrorAction SilentlyContinue }
}

function Edit-Row([int]$index) {
    switch ($index) {
        0 { $v = Read-Line 'Depot GitHub (proprietaire/depot)' $state.Repo
            if ($v -match '^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$') { $state.Repo = $v } else { Write-Host 'Format attendu : proprietaire/depot' -ForegroundColor Yellow; Start-Sleep 2 } }
        1 { $state.Bump = ($state.Bump + 1) % 5 }
        2 { if ($state.Bump -eq 3) {
                $v = Read-Line 'Version (X.Y.Z)' $state.Custom
                $parsed = $null
                if ([version]::TryParse($v, [ref]$parsed) -and $parsed.Build -ge 0 -and $parsed.Revision -lt 0) { $state.Custom = $parsed.ToString() } else { Write-Host 'Format attendu : X.Y.Z' -ForegroundColor Yellow; Start-Sleep 2 }
            } else { Write-Host 'Change d''abord le type de version sur "Version personnalisee".' -ForegroundColor Yellow; Start-Sleep 2 } }
        3 { $state.Name = Read-Line 'Nom de la release (vide = "rriSwitcher X.Y.Z")' $state.Name
            if ($state.Name -eq "rriSwitcher $(Get-Target)") { $state.Name = '' } }
        4 { $state.AppTitle = Read-Line 'Titre court affiche dans les notes de l''appli' $state.AppTitle }
        5 { Write-Host ''
            Write-Host 'Notes : une ligne par changement, ligne vide pour terminer.' -ForegroundColor Cyan
            Write-Host 'Tape "g" seul pour recuperer et modifier les notes generees par GitHub, "x" seul pour tout effacer.' -ForegroundColor DarkGray
            $lines = @()
            while ($true) {
                $l = Read-Host '>'
                if ([string]::IsNullOrWhiteSpace($l)) { break }
                if ($lines.Count -eq 0 -and $l.Trim() -eq 'g') { Get-GitHubNotes; return }
                if ($lines.Count -eq 0 -and $l.Trim() -eq 'x') { $state.NotesRaw = ''; $state.Notes = @(); return }
                $lines += $l.Trim().TrimStart('-', '*', ' ')
            }
            if ($lines.Count -gt 0) { $state.NotesRaw = ''; $state.Notes = $lines } }
        6 { $state.Prerelease = -not $state.Prerelease }
        7 { $state.Draft = -not $state.Draft }
        8 { $state.Check = -not $state.Check }
        9 { $state.Build = -not $state.Build }
        10 { $state.Trial = -not $state.Trial }
    }
}

function Show-Form {
    $selected = 0
    while ($true) {
        Clear-Host
        Write-Host '=== Publication de rriSwitcher ===' -ForegroundColor Cyan
        Write-Host ("Version installee dans les sources : " + $current) -ForegroundColor DarkGray
        Write-Host 'Haut/Bas : choisir   Entree : modifier ou valider   Echap : quitter' -ForegroundColor DarkGray
        Write-Host ''
        $rows = Get-Rows
        for ($i = 0; $i -lt $rows.Count; $i++) {
            $text = if ($rows[$i].Value) { ("{0,-44} {1}" -f $rows[$i].Label, $rows[$i].Value) } else { $rows[$i].Label }
            if ($i -eq $selected) { Write-Host ("> " + $text) -ForegroundColor Black -BackgroundColor Cyan }
            else { Write-Host ("  " + $text) }
        }
        $key = [Console]::ReadKey($true)
        switch ($key.Key) {
            'UpArrow' { $selected = ($selected + $rows.Count - 1) % $rows.Count }
            'DownArrow' { $selected = ($selected + 1) % $rows.Count }
            'Escape' { return $false }
            'Enter' {
                if ($selected -eq 11) { if (Confirm-Publish) { return $true } }
                elseif ($selected -eq 12) { return $false }
                else { Edit-Row $selected }
            }
        }
    }
}

function Confirm-Publish {
    $target = Get-Target
    $problems = @()
    if (-not $target) { $problems += 'La version est invalide.' }
    if (-not $state.Repo -and -not $state.Trial) { $problems += 'Renseigne le depot GitHub.' }
    if ($target -and $state.Bump -ne 4 -and $target -le $current -and -not $state.Trial) { $problems += 'La version doit etre superieure a la version actuelle (' + $current + ').' }
    if ($state.Prerelease) { $problems += 'Attention : une pre-release n''est jamais proposee par la mise a jour automatique.' }
    Clear-Host
    Write-Host '=== Recapitulatif ===' -ForegroundColor Cyan
    Write-Host ("Version : $current -> $target")
    Write-Host ("Release : " + (Get-ReleaseName) + "   (tag v$target)")
    Write-Host ("Depot   : " + $state.Repo)
    Write-Host ("Notes   : " + $(if ($state.NotesRaw) { 'texte GitHub (modifiable)' } elseif ($state.Notes.Count) { ($state.Notes -join ' / ') } else { 'rriSwitcher ' + $target }))
    Write-Host ("Options : verifier=" + (Show-Flag $state.Check) + " compiler=" + (Show-Flag $state.Build) + " brouillon=" + (Show-Flag $state.Draft) + " essai=" + (Show-Flag $state.Trial))
    Write-Host ''
    foreach ($p in $problems) { Write-Host ("! " + $p) -ForegroundColor Yellow }
    if ($problems | Where-Object { $_ -notlike 'Attention*' }) { Write-Host ''; Write-Host 'Corrige ces points puis reessaie. (Entree)'; [void][Console]::ReadKey($true); return $false }
    Write-Host ''
    Write-Host 'Entree : lancer   Echap : revenir' -ForegroundColor Green
    while ($true) {
        $k = [Console]::ReadKey($true)
        if ($k.Key -eq 'Enter') { return $true }
        if ($k.Key -eq 'Escape') { return $false }
    }
}

# ---------- publication ----------
function Step([string]$text) { Write-Host ''; Write-Host ("== " + $text) -ForegroundColor Cyan }

function Invoke-Publish {
    $target = Get-Target
    $tag = "v$target"
    $name = Get-ReleaseName
    $changed = @{}
    $ok = $false
    try {
        if (-not $state.Trial) {
            Step 'Verification de GitHub'
            if (-not (Get-Command gh -ErrorAction SilentlyContinue)) { throw 'GitHub CLI (gh) est introuvable : https://cli.github.com' }
            if ((Invoke-Native 'gh' @('auth', 'status') -Quiet) -ne 0) { throw 'gh n''est pas connecte. Lance : gh auth login' }
            if ((Invoke-Native 'gh' @('release', 'view', $tag, '--repo', $state.Repo) -Quiet) -eq 0) { throw "La release $tag existe deja sur $($state.Repo). Choisis une autre version." }
        }
        if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw 'Go est introuvable dans le PATH.' }

        Step 'Mise a jour des fichiers du projet'
        $edit = {
            param([string]$rel, [scriptblock]$transform)
            $file = Read-Project $rel
            $new = & $transform $file.Text
            if ($new -ne $file.Text) {
                if (-not $changed.ContainsKey($rel)) { $changed[$rel] = $file }
                Save-Project $file $new
            }
        }
        & $edit $aboutPath {
            param($t)
            $t = [regex]::Replace($t, 'const Version = "[0-9.]+"', "const Version = `"$target`"")
            $t = [regex]::Replace($t, 'const UpdateRepository = "[^"]*"', "const UpdateRepository = `"$($state.Repo)`"")
            $t
        }
        & $edit 'Lisez-moi.txt' { param($t) [regex]::Replace($t, '^rriSwitcher [0-9]+\.[0-9]+\.[0-9]+', "rriSwitcher $target") }
        & $edit 'Test-interface.ps1' { param($t) [regex]::Replace($t, "Find 'rriSwitcher [0-9]+\.[0-9]+\.[0-9]+'", "Find 'rriSwitcher $target'") }
        & $edit 'cmd/relais/ui/app.js' {
            param($t)
            $old = [regex]::Match($t, 'const releaseId = "([^"]+)";').Groups[1].Value
            if ($old -eq "$target") { return $t }
            $t = [regex]::Replace($t, 'const releaseId = "[^"]+";', "const releaseId = `"$target`";")
            $marker = '  [releaseId,'
            $at = $t.IndexOf($marker)
            if ($at -lt 0) { Write-Host 'Notes de l''appli : entree [releaseId,...] introuvable, non mise a jour.' -ForegroundColor Yellow; return $t }
            $lines = if ($state.Notes.Count -gt 0) { $state.Notes } else { @("rriSwitcher $target.") }
            $items = ($lines | ForEach-Object { ConvertTo-Json ([string]$_) -Compress }) -join ','
            $nl = if ($t.Contains("`r`n")) { "`r`n" } else { "`n" }
            $months = @('janvier', "f$([char]0xE9)vrier", 'mars', 'avril', 'mai', 'juin', 'juillet', "ao$([char]0xFB)t", 'septembre', 'octobre', 'novembre', "d$([char]0xE9)cembre")
            $today = Get-Date
            $dateText = "$($today.Day) $($months[$today.Month - 1]) $($today.Year)"
            if ($today.Day -eq 1) { $dateText = "1er " + $months[$today.Month - 1] + " $($today.Year)" }
            $entry = $marker + (ConvertTo-Json ([string]$dateText) -Compress) + ',' + (ConvertTo-Json ([string]$state.AppTitle) -Compress) + ',[' + $items + ']],' + $nl
            $t.Substring(0, $at) + $entry + '  ["' + $old + '",' + $t.Substring($at + $marker.Length)
        }
        Write-Host ("Fichiers modifies : " + ($(if ($changed.Count) { $changed.Keys -join ', ' } else { 'aucun' })))

        $env:CGO_ENABLED = '0'
        if ($state.Check -or $state.Build) {
            Step 'Archive des sources'
            if ((Invoke-Native 'go' @('run', './cmd/sourcebundle')) -ne 0) { throw 'Archive source indisponible.' }
        }
        if ($state.Check) {
            Step 'go vet'
            if ((Invoke-Native 'go' @('vet', '-tags', 'production', './...')) -ne 0) { throw 'go vet a signale des erreurs.' }
            Step 'Tests Go'
            if ((Invoke-Native 'go' @('test', '-tags', 'production', './...')) -ne 0) { throw 'Des tests ont echoue.' }
        }
        if ($state.Build) {
            Step 'Compilation de rriSwitcher.exe'
            $flags = @('build', '-buildvcs=false', '-trimpath', '-tags', 'production', '-ldflags', '-s -w -H=windowsgui', '-o', 'rriSwitcher.exe', './cmd/relais')
            if ((Invoke-Native 'go' $flags) -ne 0) { throw 'La compilation a echoue.' }
        }
        if (-not (Test-Path -LiteralPath (Join-Path $PSScriptRoot 'rriSwitcher.exe'))) { throw 'rriSwitcher.exe est introuvable : active la compilation.' }
        $size = [math]::Round((Get-Item -LiteralPath (Join-Path $PSScriptRoot 'rriSwitcher.exe')).Length / 1MB, 1)
        Write-Host ("rriSwitcher.exe pret (" + $size + " Mo)") -ForegroundColor Green

        if ($state.Trial) {
            Write-Host ''
            Write-Host 'Mode essai : rien n''a ete publie et les fichiers du projet sont restaures.' -ForegroundColor Yellow
        } else {
            Step ("Creation de la release " + $tag)
            $ghArgs = @('release', 'create', $tag, 'rriSwitcher.exe', 'SHA256SUMS.txt', 'internal/relaisui/sources.zip', '--repo', $state.Repo, '--title', $name)
            $notesFile = $null
            $notesFile = Join-Path ([System.IO.Path]::GetTempPath()) ("relais-notes-" + [guid]::NewGuid().ToString('N') + '.md')
            $body = if ($state.NotesRaw) { $state.NotesRaw } elseif ($state.Notes.Count) { ($state.Notes | ForEach-Object { '- ' + $_ }) -join "`n" } else { "rriSwitcher $target" }
            $digest = (Get-FileHash -LiteralPath 'rriSwitcher.exe' -Algorithm SHA256).Hash.ToLowerInvariant()
            [System.IO.File]::WriteAllText((Join-Path $PSScriptRoot 'SHA256SUMS.txt'), "$digest  rriSwitcher.exe`n", [System.Text.Encoding]::ASCII)
            $body += "`n`nSHA-256 (rriSwitcher.exe) : $digest"
            if ((Get-AuthenticodeSignature -LiteralPath 'rriSwitcher.exe').Status -ne 'Valid') {
                $body += "`n`nCette version ne porte pas de signature Authenticode valide. Windows SmartScreen peut afficher un avertissement. Verifiez la provenance et le SHA-256 avant de lancer rriSwitcher."
            }
            [System.IO.File]::WriteAllText($notesFile, $body, (Get-Utf8 $false))
            $ghArgs += @('--notes-file', $notesFile)
            if ($state.Prerelease) { $ghArgs += '--prerelease' }
            if ($state.Draft) { $ghArgs += '--draft' }
            try { $code = Invoke-Native 'gh' $ghArgs } finally { if ($notesFile) { Remove-Item -LiteralPath $notesFile -ErrorAction SilentlyContinue } }
            if ($code -ne 0) { throw 'La creation de la release a echoue.' }
            $eap = $ErrorActionPreference
            $ErrorActionPreference = 'Continue'
            $url = & gh release view $tag --repo $state.Repo --json url --jq .url 2>$null
            $ErrorActionPreference = $eap
            Write-Host ''
            Write-Host ("OK - " + $name + " publiee.") -ForegroundColor Green
            if ($url) { Write-Host $url }
            Write-Host 'Les rriSwitcher deja installes proposeront la mise a jour au prochain demarrage.'
            $ok = $true
        }
    } catch {
        Write-Host ''
        Write-Host ("ERREUR : " + $_.Exception.Message) -ForegroundColor Red
    } finally {
        # Un essai ou un echec ne laisse aucune modification derriere lui.
        if (-not $ok) {
            foreach ($rel in $changed.Keys) { Save-Project $changed[$rel] $changed[$rel].Text }
            if ($changed.Count) { Write-Host 'Les fichiers du projet ont ete restaures.' -ForegroundColor DarkGray }
        }
    }
}

if (Show-Form) {
    Clear-Host
    Invoke-Publish
    Write-Host ''
    Read-Host 'Appuie sur Entree pour fermer'
}
