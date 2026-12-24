node{
    def nodeHome = tool name: 'node-24', type: 'nodejs'
    def goHome = tool name: 'go-1.25', type: 'go'
    env.PATH = "${goHome}/bin:${nodeHome}/bin:${env.PATH}"
    
    try{ 
        stage("cloning the code"){
            git branch: 'main', changelog: false, credentialsId: 'gitHubCreds', poll: false, url: 'https://github.com/devopschenna7/institute-platform.git'
        }
        stage('frontend compile') {
            sh "cd frontend && npm ci && npm run build"
         }
        stage('backend compile'){
            sh """
             cd backend
             go build -o app ./cmd/api
             """
        }
        stage("frontend unit test cases"){
            sh """
               cd frontend 
               npm test -- --run
            """
        }
        stage("backend unit test cases"){
            sh """
               cd backend 
               go test ./... -coverprofile=coverage.out
            """
        }
        stage("sonarqube analysis"){
            def scannerHome = tool name: 'sonar-scanner', type: 'hudson.plugins.sonar.SonarRunnerInstallation'
            withSonarQubeEnv('sonarqube'){
                parallel(
                    "backend scan": {
                        sh """
                          cd backend
                          ${scannerHome}/bin/sonar-scanner \
                            -Dsonar.projectKey=institute-backend \
                            -Dsonar.sources=. \
                            -Dsonar.exclusions=**/*_test.go \
                            -Dsonar.tests=. \
                            -Dsonar.test.inclusions=**/*_test.go \
                            -Dsonar.go.coverage.reportPaths=coverage.out
                        """
                    },
                    "frontend scan": {
                        sh """
                          cd frontend
                          ${scannerHome}/bin/sonar-scanner \
                            -Dsonar.projectKey=institute-frontend \
                            -Dsonar.sources=src \
                            -Dsonar.exclusions=**/node_modules/**,**/*.test.js
                        """
                    }
                )
            }
        }
        stage("quality gate"){
            timeout(time: 5, unit: 'MINUTES'){
                def qg = waitForQualityGate()
                if (qg.status != 'OK') { error "Quality gate failed: ${qg.status}" }
            }
        }
        stage("docker build"){
            def tag = env.BUILD_NUMBER
            parallel(
                "frontend image build":{
                    sh "cd frontend && docker build -t devopschenna/frontend:${tag} ."
                },
                "backend image build":{
                    sh "cd backend && docker build -t devopschenna/backend:${tag} ."
                }
            )
        }
        stage("push to registry"){
            def tag = env.BUILD_NUMBER
            parallel(
                "frotend image push": {
                     withCredentials([usernamePassword(credentialsId: 'DockerCreds', passwordVariable: 'DOCKER_PASS', usernameVariable: 'DOCKER_USER')]) {
                     sh """
                         echo ${DOCKER_PASS} | docker login -u ${DOCKER_USER} --password-stdin
                         docker push ${DOCKER_USER}/frontend:${tag}
                         docker logout
                     """
                  }
                },
                "backend image push": {
                     withCredentials([usernamePassword(credentialsId: 'DockerCreds', passwordVariable: 'DOCKER_PASS', usernameVariable: 'DOCKER_USER')]) {
                     sh """
                         echo ${DOCKER_PASS} | docker login -u ${DOCKER_USER} --password-stdin
                         docker push ${DOCKER_USER}/backend:${tag}
                         docker logout
                     """
                  }
                }
            )
        }
        stage("deploy to dev"){
            retry(3){
                timeout(time: 2, unit: 'MINUTES'){
                    withCredentials([file(credentialsId: 'kubeconfig', variable: 'KUBECONFIG')]) {
                    sh """ 
                        kubectl get nodes
                        kubectl -n institute set image deployment/frontend frontend=devopschenna/frontend:${env.BUILD_NUMBER}
                        kubectl -n institute set image deployment/backend backend=devopschenna/backend:${env.BUILD_NUMBER}
                        kubectl -n institute rollout status deployment/frontend
                        kubectl -n institute rollout status deployment/backend
                    """
                   }
                }
                  
            }
        }
        
   }catch(e){
        currentBuild.result = 'FAILURE'
        e.message()
        throw e
   }finally{
        sendNotification()
        try{
            def tag = env.BUILD_NUMBER
            sh " docker image prune -f "
            sh "docker rmi ${DOCKER_USER}/frontend:${tag}  ${DOCKER_USER}/backend:${tag}"
            cleanWs()
        }catch(ignored){
            echo "Cleanup is skipped: ${ignored.message}"
        }
   }

}

def sendNotification() {
    def result = currentBuild.currentResult
    def subject = "${env.JOB_NAME} - BUILD # ${env.BUILD_NUMBER} - ${result}"
    if(result == 'SUCCESS'){
            emailext(
                to: 'codekerdos@gmail.com',
                subject: "${subject}",
	            body: "${env.JOB_NAME} - BUILD # ${env.BUILD_NUMBER} - ${result} - Check console output at ${env.BUILD_URL} to view the results.",
	            attachLog: true
       	    )
    } else{
        emailext(
                to: 'codekerdos@gmail.com',
                subject: "${subject}",
	            body: "${env.JOB_NAME} - BUILD # ${env.BUILD_NUMBER} - ${result} - Check console output at ${env.BUILD_URL} to view the results.",
	            attachLog: true
       	    )
    }
}