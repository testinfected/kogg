Feature: Report why pods don't start
  A component whose pods don't start says why at the end of its message:
  what is missing, or what keeps its pods from being created, scheduled or
  pulled.

  Scenario: A component whose Secret doesn't exist says so, until it exists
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
              env:
                - name: DATABASE_PASSWORD
                  from:
                    secret: database
                    key: password
      """
    Then the components of the Application "shop" are:
      | name | ready | message                                         |
      | api  | false | 0 of 1 replicas ready: Secret "database" not found |
    And the Application "shop" is not ready, with the reason "ComponentsNotReady" and a message containing "api"
    And the Application "shop" is not stalled
    When the Secret "database" is created with:
      | key      | value  |
      | password | s3cr3t |
    Then the Application "shop" is ready
    And the components of the Application "shop" are:
      | name | ready | message |
      | api  | true  |         |

  Scenario Outline: A component says which ConfigMap or key is missing
    Given the Secret "database" with:
      | key      | value  |
      | password | s3cr3t |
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
              env:
                - name: VALUE
                  from: { <source>: <name>, key: <key> }
      """
    Then the components of the Application "shop" are:
      | name | ready | message                         |
      | api  | false | 0 of 1 replicas ready: <cause> |

    Examples:
      | source    | name     | key      | cause                                        |
      | configMap | settings | color    | ConfigMap "settings" not found               |
      | secret    | database | username | key "username" not found in Secret "database" |

  Scenario: A component whose image can't be pulled says so
    When the application developer applies the Application "shop" with the components:
      | name | type      | image                      |
      | api  | stateless | registry.invalid/api:0.0.0 |
    Then the components of the Application "shop" are:
      | name | ready | message                                                                                         |
      | api  | false | 0 of 1 replicas ready: image "registry.invalid/api:0.0.0" can't be pulled: registry unreachable |

  Scenario: A component whose pods no node can run says so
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
              resources:
                memory:
                  request: 500Gi
      """
    Then the component "api" of the Application "shop" is not ready, with a message containing "0 of 1 replicas ready: pods can't be scheduled: "
    And the component "api" of the Application "shop" is not ready, with a message containing "Insufficient memory"

  Scenario: A component whose pods the cluster refuses to create says so
    Given the namespace allows no pods
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | api  | stateless | nginx:1.27 |
    Then the component "api" of the Application "shop" is not ready, with a message containing "0 of 1 replicas ready: pods can't be created: "
    And the component "api" of the Application "shop" is not ready, with a message containing "exceeded quota"

  Scenario: While a change can't roll out, the component gives the cause of its new pods
    Given the application developer applied the Application:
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
    And the component "api" of the Application "shop" is not ready, with a message containing "the container exits with code 3"
    When the application developer applies the Application "shop" with the components:
      | name | type      | image                      |
      | api  | stateless | registry.invalid/api:0.0.0 |
    Then the Application "shop" is reconciling, with the reason "Progressing" and a message containing "1 old replica left"
    And the components of the Application "shop" are:
      | name | ready | message                                                                                         |
      | api  | false | 0 of 1 replicas ready: image "registry.invalid/api:0.0.0" can't be pulled: registry unreachable |
