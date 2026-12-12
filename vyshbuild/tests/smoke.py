"""Run against the published gateway with Python 3, no third-party packages."""
import json
import os
from pathlib import Path
import subprocess
import sys
import uuid
from urllib.request import Request, urlopen
from urllib.error import HTTPError

BASE = os.getenv("BASE_URL", "http://127.0.0.1:8080")
FIXTURES = Path(__file__).parent / "testdata"


def call(path, status=200, body=None, headers=None):
    req = Request(BASE + "/api/v1/" + path, data=body, headers=headers or {})
    try:
        response = urlopen(req, timeout=22)
    except HTTPError as exc:
        response = exc
    with response:
        payload = response.read()
        assert response.code == status, (path, response.code, payload[:500])
        return json.loads(payload)


def upload(assignment, filename="passed.zip", key=None, status=201):
    boundary = uuid.uuid4().hex
    fields = {"student_id": "student-42", "assignment_id": assignment}
    entries = [f'--{boundary}\r\nContent-Disposition: form-data; name="{name}"\r\n\r\n{value}\r\n'
               for name, value in fields.items()]
    entries.append(f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="{filename}"\r\n'
                   'Content-Type: application/zip\r\n\r\n')
    body = "".join(entries).encode() + (FIXTURES / filename).read_bytes() + f"\r\n--{boundary}--\r\n".encode()
    return call("submissions", status, body, {
        "Content-Type": "multipart/form-data; boundary=" + boundary,
        "Idempotency-Key": key or str(uuid.uuid4()),
    })


def basic():
    assignment = "test-" + uuid.uuid4().hex
    key = str(uuid.uuid4())
    result = upload(assignment, key=key)
    assert result["status"] == "PASSED" and result["submission"]["id"] == key
    assert upload(assignment, key=key) == result
    upload(assignment, "failed.zip", key=key, status=409)
    assert upload(assignment, "failed.zip")["status"] == "FAILED"
    upload(assignment + "-other")
    assert call("submissions/" + key) == result["submission"]
    assert call("submissions/" + key + "/report") == result["report"]
    assert call("submissions/" + key + "/analyze", body=b"") == result
    summary = call("assignments/" + assignment + "/reports")
    assert (summary["passed"], summary["failed"], len(summary["items"])) == (1, 1, 2)
    call("submissions/" + str(uuid.uuid4()), 404)
    call("submissions", 400, b"")
    upload("bad id", status=400)
    print("OK: submission, idempotency, conflict, failed report, filtering, 400, 404")


def compose(operation, service):
    subprocess.run(["docker", "compose", operation, service], check=True)
    if operation == "start":
        subprocess.run(["docker", "compose", "up", "-d", "--wait", service], check=True)


def failures(control=compose):
    assignment = "test-" + uuid.uuid4().hex
    for service in ("store", "submission", "analysis"):
        control("stop", service)
        try:
            error = upload(assignment, status=503)
            assert error["code"] == service + "_unavailable", error
        finally:
            control("start", service)
    key = error["submission_id"]
    path = "assignments/" + assignment + "/reports"
    assert call(path)["pending"] == 1
    call("submissions/" + key + "/report", 404)
    assert call("submissions/" + key + "/analyze", body=b"")["status"] == "PASSED"
    summary = call(path)
    assert summary["pending"] == 0 and summary["passed"] == 1
    print("OK: store, submission and analysis outages, pending submission, recovery")


if __name__ == "__main__":
    basic()
    if "--failures" in sys.argv:
        failures()
