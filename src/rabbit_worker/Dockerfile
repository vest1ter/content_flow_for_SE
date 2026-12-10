FROM python:3.13
ENV POETRY_REQUESTS_TIMEOUT=120 POETRY_INSTALLER_MAX_WORKERS=4 PIP_DEFAULT_TIMEOUT=120


ENV PYTHONPATH=/rabbit_worker

WORKDIR /rabbit_worker

RUN pip install --upgrade pip && \
    pip install poetry


COPY pyproject.toml poetry.lock ./


ENV POETRY_REQUESTS_TIMEOUT=120 POETRY_INSTALLER_MAX_WORKERS=4 PIP_DEFAULT_TIMEOUT=120
RUN poetry config virtualenvs.create false && \
    poetry install --no-interaction --no-ansi --no-root

COPY . .

CMD ["python", "src/main.py"]
