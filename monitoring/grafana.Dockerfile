# Build context: .runtime/phase33-tools (ignored; verified official OSS binary).
FROM python:3.12-slim@sha256:2f17fc044b579bab302c2e8054d3a686e2cb9a83de48e70534b94cd8ebbe06a9
COPY grafana-verified.tar.gz /tmp/grafana.tar.gz
RUN echo 'b5f15e29cb815c24eaf631ebaab1729608d9c44606bdef24e5248ccbeba2e95e  /tmp/grafana.tar.gz' | sha256sum -c - \
    && mkdir -p /usr/share/grafana /var/lib/grafana /etc/grafana \
    && tar -xzf /tmp/grafana.tar.gz -C /usr/share/grafana --strip-components=1 \
    && rm /tmp/grafana.tar.gz \
    && chown -R 472:472 /var/lib/grafana /etc/grafana
ENV GF_PATHS_HOME=/usr/share/grafana GF_PATHS_DATA=/var/lib/grafana GF_PATHS_LOGS=/var/lib/grafana/log GF_PATHS_PLUGINS=/var/lib/grafana/plugins GF_PATHS_PROVISIONING=/etc/grafana/provisioning
WORKDIR /usr/share/grafana
USER 472:472
ENTRYPOINT ["/usr/share/grafana/bin/grafana", "server"]
