# The conformance suite's CI runner, scripts/run-test-plan.py, with the two
# modules it imports, at the commit that release-v5.3.5 tags. Each file is
# verified against its sha256, and each Python package, with every one of
# its dependencies, against the hash in requirements.txt.
#
# The base image is pinned by tag and digest. requirements.txt holds wheels
# for its Python minor version, so Dependabot proposes only patch releases of
# it (docs/harness.md, Versions).

FROM python:3.13.18-slim-trixie@sha256:608ead88b4be5e5f73e861b3fc7cc07076c9565a907051140a252e4d7be36534

COPY requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir --require-hashes --only-binary :all: -r /tmp/requirements.txt

ARG SUITE_SCRIPTS=https://gitlab.com/openid/conformance-suite/-/raw/246b2c14b8562012b02d0ac462d667fe49e1a937/scripts
ADD --checksum=sha256:30bffed4f9796701eeb0d78a853010a9fdc16aad7e10a054a14f12bf19b4ef25 ${SUITE_SCRIPTS}/run-test-plan.py /suite/
ADD --checksum=sha256:660214cc6ca9b3c09297f61908a575db7b1552e8f44eecd5740d1c27fa2cfca8 ${SUITE_SCRIPTS}/conformance.py /suite/
ADD --checksum=sha256:2b00870b2dc46f1d44d047c715c0ef6978f24ece97a4a9d3b48ceeea8d01830f ${SUITE_SCRIPTS}/test_plan_parser.py /suite/
# The runner reads every file in certs-keys/ beside it, to substitute into
# configurations that name them; pulsar's names none, so it stays empty.
# Everything is made readable by any user: the container runs as whoever
# runs make conformance, and without this they could not read what ADD
# fetched, even with ADD --chmod=644.
RUN mkdir /suite/certs-keys && chmod -R a+rX /suite

COPY --chmod=755 run.sh /run.sh
ENTRYPOINT ["/run.sh"]
