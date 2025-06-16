let mediaRecorder: MediaRecorder | null = null;
let stream: MediaStream | null = null;

export function startStreaming(onTranscript: (text: string) => void) {
	if (mediaRecorder && mediaRecorder.state === "recording") {
		mediaRecorder.stop();
	}
	navigator.mediaDevices.getUserMedia({ audio: true }).then((mediaStream) => {
		stream = mediaStream;

		const recorder = new MediaRecorder(mediaStream, {
			mimeType: "audio/ogg"
		});

		const chunks: Blob[] = [];

		recorder.addEventListener("dataavailable", (event) => {
			chunks.push(event.data);
		});

		recorder.addEventListener("stop", async () => {
			const blob = new Blob(chunks, {
				type: "audio/ogg"
			});
			const formData = new FormData();
			formData.append("audio", blob, "recording.ogg");

			const resp = await fetch("http://localhost:7800/transcribe", {
				method: "POST",
				body: formData,
			});

			if(resp.ok) {
				const data = await resp.json();
				onTranscript(data.transcription);
			}
		});

		recorder.start(500);
		mediaRecorder = recorder;
	});
}

export function stopStreaming() {
  	if (mediaRecorder && mediaRecorder.state === "recording") {
		mediaRecorder.stop();
	}
	if (stream) {
		stream.getTracks().forEach(track => {
			track.stop();
		});
		stream = null;
	}
}