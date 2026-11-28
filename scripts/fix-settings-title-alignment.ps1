param(
    [string]$WinUser,
    # Read the profiles from this directory instead of the user's Stream Deck
    # profiles (used by scripts/test-fix-settings-title-alignment.sh).
    [string]$ProfilesRoot
)

if ([string]::IsNullOrWhiteSpace($WinUser)) {
    $WinUser = $env:UserName
}

$profilesRoot = $ProfilesRoot
if ([string]::IsNullOrWhiteSpace($profilesRoot)) {
    $profilesRoot = "C:\Users\$WinUser\AppData\Roaming\Elgato\StreamDeck\ProfilesV3"
}
if (-not (Test-Path -LiteralPath $profilesRoot)) {
    Write-Host "profiles root not found: $profilesRoot"
    exit 0
}

$productId = (Get-Content (Join-Path $PSScriptRoot "product.env") | Where-Object { $_ -match '^PRODUCT_ID=' }) -replace '^PRODUCT_ID=', ''
$settingsAction = "$productId.settings"

# Sets a state value and reports whether it changed. Stream Deck stores a state
# that was never edited as an empty object, so the property may not exist yet.
function Set-StateValue($state, [string]$name, $value) {
    $prop = $state.PSObject.Properties[$name]
    if ($null -eq $prop) {
        $state | Add-Member -NotePropertyName $name -NotePropertyValue $value
        return $true
    }
    if ($prop.Value -ne $value) {
        $prop.Value = $value
        return $true
    }
    return $false
}

$updatedFiles = 0
$errorCount = 0

Get-ChildItem -LiteralPath $profilesRoot -Recurse -Filter manifest.json -File | ForEach-Object {
    $path = $_.FullName
    try {
        $raw = Get-Content -LiteralPath $path -Raw -ErrorAction Stop
        if ([string]::IsNullOrWhiteSpace($raw)) {
            return
        }

        $doc = $raw | ConvertFrom-Json -ErrorAction Stop
        $changed = $false

        foreach ($controller in @($doc.Controllers)) {
            if ($null -eq $controller -or $null -eq $controller.Actions) {
                continue
            }

            foreach ($entry in $controller.Actions.PSObject.Properties) {
                $action = $entry.Value
                if ($null -eq $action) {
                    continue
                }
                if ($action.UUID -ne $settingsAction) {
                    continue
                }
                if ($null -eq $action.States) {
                    continue
                }

                foreach ($state in @($action.States)) {
                    if ($null -eq $state) {
                        continue
                    }
                    if (Set-StateValue $state "TitleAlignment" "top") { $changed = $true }
                    if (Set-StateValue $state "FontSize" 9) { $changed = $true }
                    $titleProp = $state.PSObject.Properties["Title"]
                    if ($null -eq $titleProp) {
                        $state | Add-Member -NotePropertyName Title -NotePropertyValue "Refresh Rate"
                        $changed = $true
                    }
                    elseif ([string]::IsNullOrWhiteSpace([string]$state.Title)) {
                        $state.Title = "Refresh Rate"
                        $changed = $true
                    }
                    if (Set-StateValue $state "ShowTitle" $false) { $changed = $true }
                }
            }
        }

        if ($changed) {
            $json = $doc | ConvertTo-Json -Depth 100 -Compress
            [System.IO.File]::WriteAllText($path, $json, [System.Text.UTF8Encoding]::new($false))
            $updatedFiles++
            Write-Host "updated profile manifest: $path"
        }
    }
    catch {
        $errorCount++
        Write-Warning ("failed to process {0}: {1}" -f $path, $_.Exception.Message)
    }
}

Write-Host "settings title state migration complete. updated_files=$updatedFiles errors=$errorCount"
