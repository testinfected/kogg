Feature: Report the status of stateful components
  A stateful component is ready once each of its replicas runs its latest
  change and is ready, and one whose volume can't be bound says so, without
  stalling its Application.

  Scenario: A stateful component is ready once its replicas are
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: db
            type: stateful
            properties:
              image: nginx:1.27
              replicas: 2
              volumes:
                - name: data
                  path: /usr/share/nginx/html
                  size: 64Mi
      """
    Then the Application "shop" is ready
    And the observations of the component "db" of the Application "shop" are:
      | replicas | 2/2                              |
      | address  | db.<namespace>.svc.cluster.local |

  @wip
  Scenario: A component whose volume can't be bound says so
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: db
            type: stateful
            properties:
              image: nginx:1.27
              volumes:
                - name: data
                  path: /usr/share/nginx/html
                  size: 64Mi
                  storageClass: does-not-exist
      """
    Then the components of the Application "shop" are:
      | name | ready | message                                                                             |
      | db   | false | 0 of 1 replicas ready: volume "data" can't be bound: storage class "does-not-exist" not found |
    And the Application "shop" is not stalled

  @wip
  Scenario: A replica whose container fails gives the cause of spec 0007
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: db
            type: stateful
            properties:
              image: nginx:1.27
              command: [sh, -c, "exit 3"]
      """
    Then the components of the Application "shop" are:
      | name | ready | message                                                                 |
      | db   | false | 0 of 1 replicas ready: the container exits with code 3, and is restarted |
    And the Application "shop" is not stalled

  @wip
  Scenario: A replica that never started runs once its component is fixed
    Given the application developer applied the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: db
            type: stateful
            properties:
              image: registry.invalid/db:0.0.0
      """
    And the components of the Application "shop" are:
      | name | ready | message                                                                                        |
      | db   | false | 0 of 1 replicas ready: image "registry.invalid/db:0.0.0" can't be pulled: registry unreachable |
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: db
            type: stateful
            properties:
              image: nginx:1.27
      """
    Then the component "db" of the Application "shop" is ready
