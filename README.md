# ffweb-backend

Backend service for **FFWeb** — a web-based media converter powered by FFmpeg.

This service is responsible for handling media conversion requests and executing FFmpeg jobs.

FFWeb Frontend: https://github.com/XFloor-Tech/ffweb-frontend

---

## FFmpeg Usage

This project uses FFmpeg as an **external dependency**.

FFmpeg is executed via the [`ffmpeg-go`](https://github.com/u2takey/ffmpeg-go) library, which is a pure-Go wrapper around the FFmpeg CLI.  
FFmpeg must be installed and available in the runtime environment.

This project does not bundle, modify, or link against FFmpeg libraries.

---

## License

MIT License
