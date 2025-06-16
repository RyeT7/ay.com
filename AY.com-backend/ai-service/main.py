from flask import Flask, request, jsonify
from flask_cors import CORS
import numpy as np
from transformers import WhisperForConditionalGeneration, WhisperProcessor, WhisperConfig
import torch
import os
import librosa
import tempfile

app = Flask(__name__)
CORS(app)

model_dir = "D:\\TPA Web\\AY.com\\AY.com-backend\\ai-service\\final_model"
print("Files in final_model:", os.listdir(model_dir))

try:
    config = WhisperConfig.from_pretrained(
        model_dir
    )

    model = WhisperForConditionalGeneration.from_pretrained(
        model_dir,
        config=config,
        local_files_only=True,
    )

    processor = WhisperProcessor.from_pretrained(
        "openai/whisper-tiny"
    )

    device = "cuda" if torch.cuda.is_available() else "cpu"
    model = model.to(device)
except Exception as e:
    raise

def load_audio_file(file_path: str, target_sr: int = 16000) -> np.ndarray:
    try:
        audio, sr = librosa.load(file_path, sr=target_sr, mono=True)
        return audio
    except Exception as e:
        raise

@app.route('/transcribe', methods=['POST'])
def transcribe_audio():
    try:
        if 'audio' not in request.files:
            return jsonify({"error": "No audio file provided", "success": False}), 400
        
        audio_file = request.files['audio']
        
        if audio_file.filename == '':
            return jsonify({"error": "No file selected", "success": False}), 400
        
        with tempfile.NamedTemporaryFile(delete=False, suffix='.ogg') as temp_file:
            audio_file.save(temp_file.name)
            temp_file_path = temp_file.name
        
        try:
            audio_array, sr = librosa.load(temp_file_path, sr=16000, mono=True)
            
            inputs = processor(
                audio_array,
                sampling_rate=16000,
                return_tensors="pt"
            ).input_features.to(device)
            
            predicted_ids = model.generate(inputs=inputs)
            text = processor.batch_decode(predicted_ids, skip_special_tokens=True)[0]
            
            return jsonify({
                "transcription": text,
                "success": True
            })
            
        finally:
            os.unlink(temp_file_path)
    
    except Exception as e:
        return jsonify({"error": str(e), "success": False}), 500

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=7800, debug=True)