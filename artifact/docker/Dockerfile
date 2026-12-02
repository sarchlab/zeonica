# Zeonica HPCA'27 artifact:
#   E1 (OpenCGRA RTL, Fig. 4)        E2 (STONNE, Fig. 5 / Fig. 7d)
#   E3 (TT-Sim, Fig. 6 / Table II)   E4 (simulation cost, Fig. 7a-c)
#
# Build:  docker build -t zeonica-hpca27-ae .
# Run:    docker run --rm zeonica-hpca27-ae            (all four experiments)
#         docker run --rm zeonica-hpca27-ae e3         (one experiment; e1 | e2 | e3 | e4 | all)
#         docker run --rm -v "$PWD/out:/out" zeonica-hpca27-ae
#             copies each experiment's results/ and figures/ to ./out/<exp>/
#
# Every source is pinned to a commit. All Go modules are downloaded at build
# time, so the experiments run without network access.

FROM ubuntu:22.04

ARG DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends \
        ca-certificates curl git make g++ python3 python3-pip \
        fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*

# Python packages used by the plotting scripts (everything else is stdlib).
RUN pip3 install --no-cache-dir matplotlib==3.10.8 numpy==2.2.6

# Go toolchain, the version the artifact was tested with.
ARG GO_VERSION=1.25.3
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -xz -C /usr/local
ENV PATH=/usr/local/go/bin:/root/go/bin:$PATH \
    GOTOOLCHAIN=local \
    GOFLAGS=-buildvcs=false

# Pinned sources.
ARG ZEONICA_URL=https://github.com/sarchlab/zeonica.git
ARG E1_COMMIT=cc8c7f782e110d38958407b4a7aef0293d56a1a9
ARG E2_COMMIT=7b2a4964bb791f8361fa5725637492b5e54c764b
ARG E3_COMMIT=7b37cc86bd2bf7b62f13e461d1fbce871b6ce121
ARG E4_COMMIT=a953e6ae4e968304cb8cf2b091d77fd176b025a2
ARG STONNE_URL=https://github.com/stonne-simulator/stonne.git
ARG STONNE_COMMIT=22634b8b7668c2691bc2df8f612232d90839df20

WORKDIR /ae
# The Zeonica_Testbench submodule is declared with an SSH URL; fetch it over HTTPS.
RUN git config --global url."https://github.com/".insteadOf "git@github.com:" \
    && git clone --quiet "$ZEONICA_URL" zeonica-e1 \
    && git -C zeonica-e1 checkout --quiet "$E1_COMMIT" \
    && git -C zeonica-e1 submodule update --init --quiet \
    && git clone --quiet "$ZEONICA_URL" zeonica-e2 \
    && git -C zeonica-e2 checkout --quiet "$E2_COMMIT" \
    && git -C zeonica-e2 submodule update --init --quiet \
    && git clone --quiet "$ZEONICA_URL" zeonica-e3 \
    && git -C zeonica-e3 checkout --quiet "$E3_COMMIT" \
    && git clone --quiet "$ZEONICA_URL" zeonica-e4 \
    && git -C zeonica-e4 checkout --quiet "$E4_COMMIT" \
    && git clone --quiet "$STONNE_URL" stonne \
    && git -C stonne checkout --quiet "$STONNE_COMMIT"

# Download Go modules for every tree so the runs need no network.
RUN for d in zeonica-e1 zeonica-e2 zeonica-e3 zeonica-e4; do (cd "$d" && go mod download) || exit 1; done

COPY run_ae.sh /usr/local/bin/run_ae
RUN chmod +x /usr/local/bin/run_ae

ENTRYPOINT ["run_ae"]
CMD ["all"]
