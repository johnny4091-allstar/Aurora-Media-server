# Downloads ffmpeg + ffprobe for Windows into dist\ffmpeg so the installer can ship them.
# Aurora needs them to convert sound and video that browsers and TVs cannot play directly
# (Dolby/DTS audio, HEVC, MKV) and to make thumbnails.
$ErrorActionPreference = 'Stop'
$url = 'https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl-shared.zip'
$tmp = Join-Path ([IO.Path]::GetTempPath()) ("ffmpeg-" + [guid]::NewGuid())
New-Item -ItemType Directory $tmp | Out-Null
Invoke-WebRequest $url -OutFile "$tmp\ffmpeg.zip"
Expand-Archive "$tmp\ffmpeg.zip" -DestinationPath $tmp
$root = (Get-ChildItem $tmp -Directory | Select-Object -First 1).FullName
New-Item -ItemType Directory -Force dist\ffmpeg | Out-Null
Copy-Item "$root\bin\ffmpeg.exe", "$root\bin\ffprobe.exe" dist\ffmpeg\
Copy-Item "$root\bin\*.dll" dist\ffmpeg\
Copy-Item "$root\LICENSE.txt" dist\ffmpeg\FFMPEG-LICENSE.txt
& dist\ffmpeg\ffmpeg.exe -hide_banner -version | Select-Object -First 1
$enc = & dist\ffmpeg\ffmpeg.exe -hide_banner -encoders
if (-not ($enc -match 'libx264') -or -not ($enc -match ' aac ')) { throw 'this ffmpeg build lacks the H.264 or AAC encoder Aurora needs' }
"ffmpeg bundle: {0:N0} MB" -f ((Get-ChildItem dist\ffmpeg | Measure-Object Length -Sum).Sum / 1MB)
