from python:3.10.9 as builder

WORKDIR /app
COPY requirements.txt .

RUN pip install --no-cache-dir -r requirements.txt

from python:3.10.9
COPY --from=builder /root/.local /root/.local
COPY . .

EXPOSE 7800

CMD ["python", "main.py"]