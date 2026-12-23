Feature: Take values from Secrets and ConfigMaps
  An environment variable takes its value from a key of a Secret or of a
  ConfigMap in the namespace of the Application. Kubernetes gives the value
  to the container: Kogg never reads it.

  @wip
  Scenario: A container receives values from a Secret and a ConfigMap
    Given the Secret "credentials" with:
      | key      | value  |
      | password | s3cr3t |
    And the ConfigMap "settings" with:
      | key      | value |
      | greeting | Hello |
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
              command: [sh, -c]
              args:
                - echo "$GREETING $PASSWORD" > /usr/share/nginx/html/index.html && exec nginx -g "daemon off;"
              ports:
                - port: 80
              env:
                - name: GREETING
                  from:
                    configMap: settings
                    key: greeting
                - name: PASSWORD
                  from:
                    secret: credentials
                    key: password
      """
    Then a pod in the namespace gets the answer "Hello s3cr3t" from "http://web:80"

  @wip
  Scenario: A component starts once the Secret it needs exists
    Given the application developer applied the Application:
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
              env:
                - name: PASSWORD
                  from:
                    secret: credentials
                    key: password
      """
    And the Application "shop" is not ready, with the reason "ComponentsNotReady" and a message containing "web"
    And the Application "shop" is not stalled
    When the Secret "credentials" is created with:
      | key      | value  |
      | password | s3cr3t |
    Then the Application "shop" is ready
