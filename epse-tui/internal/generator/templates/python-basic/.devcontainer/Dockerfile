FROM mcr.microsoft.com/devcontainers/python:3.12

# pre-commit installieren
RUN pip3 install pre-commit

# Ollama installieren
RUN curl -fsSL https://ollama.com/install.sh | sh

WORKDIR /workspace
EXPOSE 11434
