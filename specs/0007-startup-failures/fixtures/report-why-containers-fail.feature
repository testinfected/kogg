Feature: Report why containers fail
  A component whose container starts and then fails, or never becomes
  ready, says why at the end of its message, without counting restarts.

  @wip
  Scenario: A component whose command can't start says so
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: api
            type: stateless
            properties:
              image: nginx:1.27
              command: [/bin/api]
      """
    Then the component "api" of the Application "shop" is not ready, with a message containing "0 of 1 replicas ready: the container can't start: "
    And the component "api" of the Application "shop" is not ready, with a message containing "/bin/api"

  @wip
  Scenario: A component whose container exits says with which code
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: api
            type: stateless
            properties:
              image: nginx:1.27
              command: [sh, -c, "exit 3"]
      """
    Then the components of the Application "shop" are:
      | name | ready | message                                                       |
      | api  | false | 0 of 1 replicas ready: the container exits with code 3, and is restarted |
    And the Application "shop" is not stalled

  @wip
  Scenario: A component whose container goes over its memory limit says so
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: api
            type: stateless
            properties:
              image: nginx:1.27
              command: [sh, -c, "head -c 100m /dev/zero | tail"]
              resources:
                memory:
                  limit: 32Mi
      """
    Then the components of the Application "shop" are:
      | name | ready | message                                                                 |
      | api  | false | 0 of 1 replicas ready: the container goes over its memory limit, and is restarted |

  @wip
  Scenario: A component whose readiness probe fails says so
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: api
            type: stateless
            properties:
              image: nginx:1.27
              ports:
                - port: 80
              probes:
                readiness:
                  http:
                    path: /ready
                    port: 80
      """
    Then the components of the Application "shop" are:
      | name | ready | message                                          |
      | api  | false | 0 of 1 replicas ready: its readiness probe fails |
