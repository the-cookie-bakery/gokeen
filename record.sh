#!/bin/bash

record-screen() {
    resolution="${1:?usage: record-screen WxH X,Y [outfile]}"
    offset="${2:?usage: record-screen WxH X,Y [outfile]}"
    out="${3:-output-$(date +%Y%m%d-%H%M%S).mp4}"

    sink="$(pactl get-default-sink)"
    monitor="${sink}.monitor"

    ffmpeg -y -hide_banner \
        -f pulse \
            -sample_rate 48000 \
            -channels 2 \
            -i "${monitor}" \
        -f x11grab \
            -framerate 30 \
            -video_size "${resolution}" \
            -i ":0.0+${offset}" \
        -map 0:a:0 -map 1:v:0 \
        -af "asetpts=N/SR/TB" \
        -c:v libx264 -profile:v baseline -level 3.1 \
            -pix_fmt yuv420p -preset veryfast -crf 23 \
        -c:a aac -b:a 128k \
        -movflags +faststart \
        "${out}"
}

record-screen 1920x1080 1920,0;
