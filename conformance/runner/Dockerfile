# The conformance suite's CI runner, scripts/run-test-plan.py, with the two
# modules it imports, at the commit that release-v5.3.6 tags. Each file is
# verified against its sha256, and each Python package, with every one of
# its dependencies, against the hash in requirements.txt.
#
# The base image is pinned by tag and digest. requirements.txt holds wheels
# for its Python minor version, so Dependabot proposes only patch releases of
# it. The scripts and their hashes are bumped by hand, with the suite's images
# in conformance/compose.yaml.

FROM python:3.13.18-slim-trixie@sha256:8ecf205d1da0963036b80808e1d91b2a92c6eb305ecf9e663b5b4934e33d0f1f

COPY requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir --require-hashes --only-binary :all: -r /tmp/requirements.txt

ARG SUITE_SCRIPTS=https://gitlab.com/openid/conformance-suite/-/raw/20a8e959e9502c3a48a04c895b06f17afcf9c02e/scripts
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
