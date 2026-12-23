Feature: Run a command
  A component runs the command of its image, unless it gives its own command
  and arguments.

  @wip
  Scenario: A container runs the command and the arguments of its component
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
                - echo "Hello" > /usr/share/nginx/html/index.html && exec nginx -g "daemon off;"
              ports:
                - port: 80
      """
    Then a pod in the namespace gets the answer "Hello" from "http://web:80"
