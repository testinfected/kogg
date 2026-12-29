@wip
Feature: Reject storage changes
  Kubernetes can't change the storage of a stateful component once it
  exists, so a change to it is rejected when the Application is applied,
  and nothing changes. So is a change of type, and an invalid volume.

  Rule: The storage and the type of a component can't change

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
                volumes:
                  - name: data
                    path: /usr/share/nginx/html
                    size: 64Mi
        """
      And the component "db" of the Application "shop" is ready

    Scenario Outline: A change to the storage or the type is rejected
      When the application developer applies the Application:
        """yaml
        apiVersion: kogg.io/v1alpha1
        kind: Application
        metadata:
          name: shop
        spec:
          components:
            - name: db
              type: <type>
              properties:
                image: nginx:1.27
                <volumes>
        """
      Then the Application is rejected with a message containing "<message>"
      And the StatefulSets are:
        | name | image      | replicas |
        | db   | nginx:1.27 | 1        |
      And the volumes are:
        | name      | size |
        | data-db-0 | 64Mi |

      Examples:
        | case                 | type      | volumes                                                                                                             | message                                  |
        | volume added         | stateful  | volumes: [{ name: data, path: /usr/share/nginx/html, size: 64Mi }, { name: logs, path: /var/log/nginx, size: 32Mi }] | the volumes of a component can't change  |
        | volume removed       | stateful  | volumes: []                                                                                                         | the volumes of a component can't change  |
        | volume resized       | stateful  | volumes: [{ name: data, path: /usr/share/nginx/html, size: 128Mi }]                                                 | the volumes of a component can't change  |
        | storage class        | stateful  | volumes: [{ name: data, path: /usr/share/nginx/html, size: 64Mi, storageClass: fast }]                              | the volumes of a component can't change  |
        | stateful → stateless | stateless |                                                                                                                     | the type of a component can't change     |

    Scenario: A change to the path of a volume is applied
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
                    path: /srv/data
                    size: 64Mi
        """
      Then the component "db" of the Application "shop" is ready
      And the container of the StatefulSet "db" has the volumes:
        | name | path      |
        | data | /srv/data |

  Rule: A stateless component can't become stateful

    Scenario: A change of type from stateless is rejected
      Given the application developer applied the Application "shop" with the components:
        | name | type      | image      |
        | db   | stateless | nginx:1.27 |
      When the application developer applies the Application "shop" with the components:
        | name | type     | image      |
        | db   | stateful | nginx:1.27 |
      Then the Application is rejected with a message containing "the type of a component can't change"
      And there are no StatefulSets
      And the Deployments are:
        | name | image      | replicas |
        | db   | nginx:1.27 | 1        |

  Rule: Invalid volumes are rejected

    Scenario Outline: An invalid volume is rejected
      When the application developer applies the Application:
        """yaml
        apiVersion: kogg.io/v1alpha1
        kind: Application
        metadata:
          name: shop
        spec:
          components:
            - name: db
              type: <type>
              properties:
                image: nginx:1.27
                volumes: <volumes>
        """
      Then the Application is rejected with a message containing "<message>"
      And there are no StatefulSets
      And there are no Deployments

      Examples:
        | case                   | type      | volumes                                                                    | message                              |
        | volumes for stateless  | stateless | [{ name: data, path: /data, size: 64Mi }]                                  | only a stateful component has volumes |
        | without a size         | stateful  | [{ name: data, path: /data }]                                              | size: Required value                 |
        | size of zero           | stateful  | [{ name: data, path: /data, size: "0" }]                                   | a size above zero                    |
        | unreadable size        | stateful  | [{ name: data, path: /data, size: lots }]                                  | size in body should match            |
        | relative path          | stateful  | [{ name: data, path: data, size: 64Mi }]                                   | an absolute path                     |
        | name not a DNS label   | stateful  | [{ name: Data_1, path: /data, size: 64Mi }]                                | name in body should match            |
        | same name twice        | stateful  | [{ name: data, path: /a, size: 64Mi }, { name: data, path: /b, size: 64Mi }] | Duplicate value                      |
        | same path twice        | stateful  | [{ name: a, path: /data, size: 64Mi }, { name: b, path: /data, size: 64Mi }] | a path used by one volume only       |
