@wip
Feature: Keep the data
  The data of a replica outlives its pod, scaling down, the removal of its
  component and the deletion of its Application. Kogg never deletes a
  volume, and a replica that comes back under the same name finds its own.

  Background:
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
    And the replica "db-1" wrote "kept" to "/usr/share/nginx/html/index.html"

  Scenario: The data outlives the pod of its replica
    When the pod "db-1" is deleted
    Then the component "db" of the Application "shop" is ready
    And a pod in the namespace gets the answer "kept" from "db-1.db"

  Scenario: The data outlives scaling down, and scaling up again finds it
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
              replicas: 1
              ports:
                - port: 80
              volumes:
                - name: data
                  path: /usr/share/nginx/html
                  size: 64Mi
      """
    Then the component "db" of the Application "shop" is ready
    And the pods of the component "db" are:
      | name |
      | db-0 |
    And the volumes are:
      | name      |
      | data-db-0 |
      | data-db-1 |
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
    Then the component "db" of the Application "shop" is ready
    And a pod in the namespace gets the answer "kept" from "db-1.db"

  Scenario: The data outlives the removal of its component
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then the Application "shop" is ready
    And there are no StatefulSets
    And the volumes are:
      | name      | application | component |
      | data-db-0 | shop        | db        |
      | data-db-1 | shop        | db        |

  Scenario: The data outlives the deletion of its Application
    When the application developer deletes the Application "shop", waiting for its resources to go
    Then there are no StatefulSets
    And the volumes are:
      | name      | application | component |
      | data-db-0 | shop        | db        |
      | data-db-1 | shop        | db        |

  Scenario: A component that comes back finds its data
    Given the application developer deleted the Application "shop", waiting for its resources to go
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
    Then the component "db" of the Application "shop" is ready
    And a pod in the namespace gets the answer "kept" from "db-1.db"
