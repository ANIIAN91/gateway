FROM python:3.11-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

WORKDIR /app
COPY pyproject.toml README.md requirements.txt ./
COPY src ./src
COPY config ./config
COPY skills ./skills
COPY docs ./docs
RUN pip install --no-cache-dir -e .

RUN mkdir -p /app/data /app/logs
EXPOSE 8000
CMD ["python", "-m", "researchops_gateway", "serve", "--host", "0.0.0.0", "--port", "8000"]
