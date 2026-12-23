Feature: Check the health of components
  A component says how Kubernetes tells that it can answer requests, with its
  readiness probe, and that it hangs, with its liveness probe.

  @wip
  Scenario Outline: A component whose readiness probe succeeds is ready
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: web
            type: stateless
            properties:
              image: nginx:1.27
              probes:
                readiness: <probe>
      """
    Then the Application "shop" is ready
    And the container of the Deployment "web" has a readiness probe that checks "<check>"

    Examples:
      | check   | probe                               |
      | http    | { http: { path: /, port: 80 } }     |
      | tcp     | { tcp: { port: 80 } }               |
      | command | { command: [test, -d, /etc/nginx] } |

  @wip
  Scenario: A change whose readiness probe fails doesn't replace what runs
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
    And the Application "shop" is ready
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: web
            type: stateless
            properties:
              image: nginx:1.27
              ports:
                - port: 80
              probes:
                readiness:
                  http:
                    path: /missing
                    port: 80
      """
    Then the Application "shop" is reconciling, with the reason "Progressing" and a message containing "1 old replica left"
    And the Application "shop" is not ready, with the reason "ComponentsNotReady" and a message containing "web"
    And a pod in the namespace gets an answer from "http://web:80"

  @wip
  Scenario: A container whose liveness probe fails is restarted
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: web
            type: stateless
            properties:
              image: nginx:1.27
              probes:
                liveness:
                  http:
                    path: /missing
                    port: 80
                  period: 1s
                  failures: 1
      """
    Then the container of the component "web" is restarted
