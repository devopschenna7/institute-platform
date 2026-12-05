node{
    def goHome = tool name: 'go-1.25', type: 'go'
    def nodeHome = tool name: 'node-24', type: 'nodejs'
    def result = 'SUCCESS'
    env.PATH = "${goHome}/bin:${env.PATH}"
    env.PATH = "${nodeHome}/bin:${env.PATH}"
    try{
    stage("cloning the code"){
        git branch: 'main', changelog: false, credentialsId: 'gitHubCreds', poll: false, url: 'https://github.com/devopschenna7/institute-platform.git'
    }
    stage("compile and build"){
            exit 1
            sh 'cd frontend && npm ci && npm run build'
     
    }
    stage("compile backend"){
        sh 'cd backend && go build -o app ./cmd/api'
     }
     stage('unit test cases frontend'){
         nodejs('node-24') {
        sh 'cd frontend && npm test'
    }
     }
     stage("unit test cases backend"){
         sh 'cd backend && go test -v ./...'
     }
     stage("docker build") {
         def tag = env.BUILD_NUMBER
         parallel(
             "backend image": {
                 sh "cd backend  && docker build -t devopschenna/backend:${tag} ."
             },
             "frontend image":{
                 sh "cd frontend && docker build -t devopschenna/frontend:${tag} ."
             }
        )
     }
     stage("docker push"){
         def tag = env.BUILD_NUMBER
         parallel(
            "frontend image push": {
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
         withCredentials([file(credentialsId: 'kubeconfig', variable: 'KUBECONFIG')]) {
             def tag = env.BUILD_NUMBER
              sh """
                  kubectl -n institute set image deployment/backend  backend=devopschenna/backend:${tag}
                  kubectl -n institute set image deployment/frontend frontend=devopschenna/frontend:${tag}
                  kubectl -n institute rollout status deployment/backend  
                  kubectl -n institute rollout status deployment/frontend
             """
        }
     }
    }
    catch(e){
        currentBuild.result = 'FAILURE'
        throw e   
    }
    finally{
        emailext(
            to: 'codekerdos@gmail.com',
            subject: "${env.JOB_NAME} #${env.BUILD_NUMBER} - ${currentBuild.currentResult}",
            body: '$DEFAULT_CONTENT',
            attachLog: true
        )
    }
}

// just for testing
