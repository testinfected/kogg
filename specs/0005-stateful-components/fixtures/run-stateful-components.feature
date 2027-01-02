Feature: Run stateful components
  A stateful component runs replicas that keep their names and their own
  volumes, behind a Service named after it, without an address of its own.

  @wip
  Scenario: A stateful component becomes a StatefulSet and a Service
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
              ports:
                - port: 80
              volumes:
                - name: data
                  path: /usr/share/nginx/html
                  size: 64Mi
      """
    Then the StatefulSets are:
      | name | image      | replicas |
      | db   | nginx:1.27 | 2        |
    And the Services are:
      | name | type      | address |
      | db   | ClusterIP | none    |
    And the Service "db" exposes the ports:
      | name | port | target port | protocol |
      |      | 80   | 80          | TCP      |
    And the component "db" of the Application "shop" is ready
    And the pods of the component "db" are:
      | name |
      | db-0 |
      | db-1 |

  Scenario: A stateful component without ports still has its Service
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: queue
            type: stateful
            properties:
              image: nginx:1.27
      """
    Then the Services are:
      | name  | type      | address |
      | queue | ClusterIP | none    |
    And the component "queue" of the Application "shop" is ready

  @wip
  Scenario: A replica is reached by its name, and the component by its own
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
              image: nginx:1.27
              replicas: 2
              ports:
                - port: 80
              volumes:
                - name: data
                  path: /usr/share/nginx/html
                  size: 64Mi
      """
    And the component "db" of the Application "shop" is ready
    When the replica "db-0" writes "I am db-0" to "/usr/share/nginx/html/index.html"
    And the replica "db-1" writes "I am db-1" to "/usr/share/nginx/html/index.html"
    Then a pod in the namespace gets the answer "I am db-0" from "db-0.db"
    And a pod in the namespace gets the answer "I am db-1" from "db-1.db"
    And a pod in the namespace gets an answer from "db"

  @wip
  Scenario: Each replica has its own volumes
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
                - name: logs
                  path: /var/log/nginx
                  size: 32Mi
                  storageClass: standard
      """
    Then the component "db" of the Application "shop" is ready
    And the volumes are:
      | name      | size | storage class | application | component |
      | data-db-0 | 64Mi | standard      | shop        | db        |
      | data-db-1 | 64Mi | standard      | shop        | db        |
      | logs-db-0 | 32Mi | standard      | shop        | db        |
      | logs-db-1 | 32Mi | standard      | shop        | db        |
