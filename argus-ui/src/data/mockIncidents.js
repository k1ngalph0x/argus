export const MOCK_INCIDENTS = [
  {
    incident_id: "inc_2026_05_15_001",
    fired_at: "2026-05-15T09:42:11Z",
    resolved_at: "2026-05-15T09:46:48Z",
    affected_service: "payment-svc",
    signal: "error_rate",
    diagnosis: {
      mode: "confident",
      confidence: 0.87,
      primary_cause: {
        description:
          "PR #4521 changed notification-svc's Kafka consumer offset reset policy from 'earliest' to 'latest'. This caused the consumer to skip queued messages on rebalance, leading to consumer lag spike and timeout cascades in payment-svc.",
        category: "deploy",
        implicated_artifact: { type: "pr", identifier: "4521" },
        confidence_self_reported: 0.88,
        evidence: [
          "PR #4521 merged at 2026-05-15T09:41:53Z, 18 seconds before anomaly fired",
          "Kafka rebalance logs first appear at T+3s, directly correlated with the config change",
          "Consumer lag jumped from 12 to 47000 messages in 30 seconds",
          "payment-svc context deadline errors begin at T+18s, consistent with downstream timeout",
          "HTTP p99 latency spiked from 120ms to 30000ms in payment-svc",
          "Causal chain: offset change → rebalance → lag → notification-svc stall → payment-svc timeouts",
        ],
      },
      alternatives: [
        {
          description:
            "Kafka cluster experienced unrelated broker issue or network partition",
          confidence_self_reported: 0.08,
          evidence_for: [
            "Severe consumer lag spike could indicate broker issue",
          ],
          evidence_against: [
            "No broker-level metrics show failures",
            "Rebalance triggered 3s after the exact moment offset config changed",
            "Other Kafka consumers in the cluster unaffected",
          ],
        },
        {
          description:
            "auth-svc logging change (PR #4519) introduced subtle overhead",
          confidence_self_reported: 0.04,
          evidence_for: ["Deployed 17 minutes before incident"],
          evidence_against: [
            "PR explicitly states 'no behavior change', logging only",
            "auth-svc not on critical path for payment events",
            "17-minute gap with no intermediate signals",
          ],
        },
      ],
      agreement_signal: "5/5 samples agree",
      samples_used: 5,
      samples_failed: 0,
    },
    verification: {
      feasible: true,
      promql:
        'kafka_consumer_lag{service="notification-svc",topic="payment-events"} < 1000',
      expected_value: 1000,
      expected_comparison: "less_than",
      check_after_seconds: 45,
      check_timeout_seconds: 120,
      human_explanation:
        "If PR #4521 is reverted, consumer lag should drain below 1000 messages within 90 seconds as notification-svc resumes processing.",
      status: "verified",
      action_taken: "revert",
      actioned_at: "2026-05-15T09:43:22Z",
      verified_at: "2026-05-15T09:46:48Z",
      observed_value: 247,
    },
    user_feedback: "positive",
  },
  {
    incident_id: "inc_2026_05_15_002",
    fired_at: "2026-05-15T11:18:33Z",
    resolved_at: null,
    affected_service: "search-svc",
    signal: "latency_p99",
    diagnosis: {
      mode: "novel",
      confidence: 0,
      alternatives: [
        {
          description:
            "Elasticsearch cluster performance degradation. Query latency jumped from 30ms to 800ms over 15 minutes preceding the search-svc latency spike.",
          confidence_self_reported: 0.78,
          evidence_for: [
            "elasticsearch_query_p99 degraded 30ms → 800ms (earliest signal)",
            "89 query timeout logs in search-svc starting at T-2min",
            "search-svc depends directly on elasticsearch-cluster",
            "Request rate stable, ruling out load-driven cascade",
          ],
          evidence_against: [
            "feature-flag-svc also degraded independently (10ms → 1300ms)",
            "No metrics on elasticsearch cluster health (CPU, memory, GC)",
          ],
        },
        {
          description:
            "Feature-flag-svc backend degradation cascading through search-svc",
          confidence_self_reported: 0.65,
          evidence_for: [
            "feature_flag_lookup_p99 spike 10ms → 1300ms in 5 minutes",
            "156 slow lookup logs in search-svc",
            "Magnitude matches search-svc p99 spike",
          ],
          evidence_against: [
            "Started 90s after elasticsearch degradation",
            "No deploy or config change observed for feature-flag-svc",
          ],
        },
        {
          description:
            "Shared infrastructure event (network, storage, or shared resource contention)",
          confidence_self_reported: 0.55,
          evidence_for: [
            "Three independent services degrading in close temporal proximity",
            "All show latency degradation rather than errors",
          ],
          evidence_against: [
            "No explicit shared infrastructure metrics",
            "Staggered onset times suggest cascade rather than simultaneous failure",
          ],
        },
      ],
      investigation_queries: [
        {
          query_type: "promql",
          query: "rate(elasticsearch_jvm_gc_pause_seconds[5m])",
          what_it_would_tell_you:
            "Whether elasticsearch experienced GC pauses that explain the latency jump",
        },
        {
          query_type: "promql",
          query: "elasticsearch_cluster_health_status",
          what_it_would_tell_you:
            "Whether elasticsearch had shard failures or node drops",
        },
        {
          query_type: "manual_check",
          query:
            "Check feature-flag-svc backend (Redis/config store) status for the incident window",
          what_it_would_tell_you:
            "Whether feature-flag-svc backend caused the lookup latency spike",
        },
      ],
      agreement_signal: "5/5 samples flagged as novel",
      samples_used: 5,
      samples_failed: 0,
    },
    verification: null,
    user_feedback: null,
  },
  {
    incident_id: "inc_2026_05_15_003",
    fired_at: "2026-05-15T14:02:08Z",
    resolved_at: "2026-05-15T14:04:51Z",
    affected_service: "billing-svc",
    signal: "error_rate",
    diagnosis: {
      mode: "confident",
      confidence: 0.88,
      primary_cause: {
        description:
          "Stripe API experiencing service degradation. 503 Service Unavailable responses spiking, latency exceeding timeout thresholds. Clear upstream dependency failure.",
        category: "external",
        implicated_artifact: { type: "external", identifier: "stripe-api" },
        confidence_self_reported: 0.88,
        evidence: [
          "stripe-api 503 errors at 1247 occurrences starting T+0",
          "stripe_api_p99_latency spiked 180ms → 10000ms in 90s",
          "stripe_api_5xx_rate jumped 0% → 87% in 60s",
          "billing_svc_charge_success_rate collapsed 99.7% → 12%",
          "All errors originate from Stripe API responses, not internal billing logic",
        ],
      },
      alternatives: [
        {
          description: "audit-log-svc PR introduced latency in billing path",
          confidence_self_reported: 0.05,
          evidence_for: ["Deployed 1h 52m before incident"],
          evidence_against: [
            "PR explicitly claims 'no behavior change to billing path'",
            "Only adds X-Request-ID headers — no causal mechanism to Stripe failures",
            "No internal billing-svc errors observed before Stripe degradation",
          ],
        },
      ],
      agreement_signal: "5/5 samples agree",
      samples_used: 5,
      samples_failed: 0,
    },
    verification: {
      feasible: false,
      human_explanation:
        "No internal action will fix an external dependency outage. Recommend circuit breaker activation and customer-facing status page update.",
      status: "manual",
      action_taken: "manual",
      actioned_at: "2026-05-15T14:03:14Z",
    },
    user_feedback: "positive",
  },
  {
    incident_id: "inc_2026_05_15_004",
    fired_at: "2026-05-15T16:25:44Z",
    resolved_at: "2026-05-15T16:31:02Z",
    affected_service: "checkout-svc",
    signal: "error_rate",
    diagnosis: {
      mode: "uncertain",
      confidence: 0.62,
      primary_cause: {
        description:
          "Database connection pool exhaustion on checkout-db following long-running query on checkout_orders table. Query began ~3 minutes before alert, predating the recent checkout-svc deploy.",
        category: "infra",
        implicated_artifact: { type: "service", identifier: "checkout-db" },
        confidence_self_reported: 0.78,
        evidence: [
          "Long-running query (12.4s) on checkout_orders first seen 2m42s before anomaly",
          "Active connections jumped 45 → 200 (max) within 3 minutes",
          "Deadlock rate spiked 0 → 234/min in 60s",
          "Query p99 degraded 180ms → 14000ms over 5 minutes",
          "PR #4701 disqualified — only changed response format, predates the slow query timing",
        ],
      },
      alternatives: [
        {
          description:
            "PR #4701 amplified existing database stress by altering retry behavior",
          confidence_self_reported: 0.28,
          evidence_for: [
            "Merged 90 seconds before deadlock cascade became visible",
            "Timing correlation with incident onset",
          ],
          evidence_against: [
            "PR description states 'no behavior change'",
            "Slow query predates the deploy by 2m42s",
            "No mechanism connecting response format to query performance",
          ],
        },
      ],
      agreement_signal: "3/5 samples agree (moderate)",
      samples_used: 5,
      samples_failed: 0,
    },
    verification: {
      feasible: true,
      promql: "checkout_db_active_connections < 100",
      expected_value: 100,
      expected_comparison: "less_than",
      check_after_seconds: 60,
      check_timeout_seconds: 180,
      human_explanation:
        "After killing long-running query, connection pool should drain below 100 active connections within 3 minutes.",
      status: "verified",
      action_taken: "manual",
      actioned_at: "2026-05-15T16:28:19Z",
      verified_at: "2026-05-15T16:31:02Z",
      observed_value: 58,
    },
    user_feedback: "positive",
  },
  {
    incident_id: "inc_2026_05_14_087",
    fired_at: "2026-05-14T22:11:07Z",
    resolved_at: "2026-05-14T22:14:55Z",
    affected_service: "user-api",
    signal: "error_rate",
    diagnosis: {
      mode: "confident",
      confidence: 0.85,
      primary_cause: {
        description:
          "user-db-primary EC2 instance failed status check at 22:10:34Z, causing immediate connection refused errors and triggering automatic failover to replica.",
        category: "infra",
        implicated_artifact: { type: "service", identifier: "user-db-primary" },
        confidence_self_reported: 0.88,
        evidence: [
          "EC2 instance status check failed at 22:10:34Z, 33 seconds before anomaly",
          "1834 connection refused errors to user-db-primary IP starting 22:10:36Z",
          "Connection pool dropped 32 → 0 in 40s",
          "Replication lag spiked 0.4s → 47s indicating primary degradation",
          "Automated failover initiated at 22:11:02Z",
        ],
      },
      alternatives: [
        {
          description: "Network partition between user-api and database",
          confidence_self_reported: 0.12,
          evidence_for: [
            "Connection refused errors consistent with network issues",
          ],
          evidence_against: [
            "EC2 status check failure is system-level, not network",
            "No network metrics showing packet loss or latency",
          ],
        },
      ],
      agreement_signal: "5/5 samples agree",
      samples_used: 5,
      samples_failed: 0,
    },
    verification: {
      feasible: true,
      promql: "rate(user_api_db_connection_errors_total[1m]) < 5",
      expected_value: 5,
      expected_comparison: "less_than",
      check_after_seconds: 90,
      check_timeout_seconds: 240,
      human_explanation:
        "After failover completes, connection errors should drop below baseline.",
      status: "verified",
      action_taken: "automatic_failover",
      actioned_at: "2026-05-14T22:11:02Z",
      verified_at: "2026-05-14T22:14:55Z",
      observed_value: 1,
    },
    user_feedback: "positive",
  },
];
