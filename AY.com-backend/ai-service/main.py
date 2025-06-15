from flask import Flask
from flask_socketio import SocketIO, emit
import numpy as np
from transformers import WhisperForConditionalGeneration, WhisperProcessor, WhisperConfig
import torch

app = Flask(__name__)
socketio = SocketIO(app=app, cors_allowed_origins="*", async_mode="gevent")

model_dir = "./final_model"

try:
    config = WhisperConfig(model_dir)

    model = WhisperForConditionalGeneration.from_pretrained(
        model_dir,
        config=config,
        local_files_only=True,
    )

    processor = WhisperProcessor.from_pretrained(
        model_dir
    )

    device = "cuda" if torch.cuda.is_available() else "cpu"
    model = model.to(device)
except Exception as e:
    raise

class AudioBuffer:
    def __init__(self, streamid: str):
        self.streamid = streamid
        self._chunks = bytearray()

    def extend_chunk(self, chunks: bytearray):
        self._chunks.extend(chunks)

    def get_chunks(self):
        return self._chunks
    
    def get_buffer_array(self):
        return np.frombuffer(
            self._chunks,
            dtype=np.float32
        )

audio_buffers: dict[str, AudioBuffer] = {}

@socketio.on("connect")
def handle_connect():
    print("connected")
    emit("response", {"data": "connected"})

@socketio.on("audio_chunk")
def handle_audio_chunk(data):
    stream_id = data.get("stream_id")
    chunk = data.get("chunk")

    if stream_id not in audio_buffers:
        audio_buffers[stream_id] = AudioBuffer(stream_id)

    audio_buffers[stream_id].extend_chunk(chunk)

    if len(audio_buffers[stream_id].get_chunks()) >= 16000 * 2 * 3:
        inputs = processor(
            audio_buffers[stream_id].get_buffer_array(),
            sampling_rate=16000,
            return_tensors="pt"
        ).input_features.to(device)

        predicted_ids = model.generate(inputs=inputs)
        text = processor.batch_decode(predicted_ids, skip_special_tokens=True)[0]

        emit("transciption", {"data": {
            "text": text,
            "stream_id": stream_id,
        }})

        audio_buffers[stream_id] = audio_buffers[stream_id].get_chunks()[-16000 * 2 * 1:]

@socketio.on("disconnect")
def handle_disconnect():
    print("disconnected")
    emit("response", {"data": "disconnected"})

if __name__ == "__main__":
    socketio.run(app, host="0.0.0.0", port=7900, debug=True)