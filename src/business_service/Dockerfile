FROM python:3.13
ENV POETRY_REQUESTS_TIMEOUT=120 POETRY_INSTALLER_MAX_WORKERS=4 PIP_DEFAULT_TIMEOUT=120


ENV PYTHONPATH=/business_service

WORKDIR /business_service

RUN pip install --upgrade pip && \
    pip install poetry


COPY pyproject.toml poetry.lock ./


ENV POETRY_REQUESTS_TIMEOUT=120 POETRY_INSTALLER_MAX_WORKERS=4 PIP_DEFAULT_TIMEOUT=120
RUN poetry config virtualenvs.create false && \
    poetry install --no-interaction --no-ansi --no-root

COPY . .

CMD ["python", "server.py"]
